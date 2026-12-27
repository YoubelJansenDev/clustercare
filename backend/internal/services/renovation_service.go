package services

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/clustercare/backend/internal/jobs"
	"github.com/clustercare/backend/internal/middlewares"
	"github.com/clustercare/backend/internal/models"
	"github.com/clustercare/backend/internal/repositories"
	"github.com/clustercare/backend/internal/security"
	"github.com/clustercare/backend/internal/storage"
	"github.com/google/uuid"
)

type RenovationRepo interface {
	ListFeeCatalog(ctx context.Context, renovationType string, onlyActive bool) ([]models.RenovationFeeCatalog, error)
	GetFeeCatalogByIDs(ctx context.Context, ids []uuid.UUID) ([]models.RenovationFeeCatalog, error)
	CreateFeeCatalog(ctx context.Context, f *models.RenovationFeeCatalog) error
	UpdateFeeCatalog(ctx context.Context, id uuid.UUID, req models.UpdateFeeCatalogRequest, updatedBy uuid.UUID) (*models.RenovationFeeCatalog, error)
	CreateInvoiceWithItems(ctx context.Context, inv *models.RenovationInvoice, items []models.RenovationInvoiceItem, fromStatus, publicNote string) error
	GetInvoiceByTicketID(ctx context.Context, ticketID uuid.UUID) (*models.RenovationInvoice, error)
	GetInvoiceByID(ctx context.Context, invoiceID uuid.UUID) (*models.RenovationInvoice, error)
	ListInvoices(ctx context.Context, residentID *uuid.UUID, status string, page, limit int) ([]models.RenovationInvoice, int64, error)
	AddPaymentProof(ctx context.Context, p *models.PaymentProof, ticketID uuid.UUID, fromTicketStatus, publicNote string) error
	VerifyPayment(ctx context.Context, invoiceID, ticketID, picID uuid.UUID, approved bool, rejectionReason, fromTicketStatus, toTicketStatus string, deptID *uuid.UUID, publicNote string) error
	GetPaymentProofByID(ctx context.Context, invoiceID, proofID uuid.UUID) (*models.PaymentProof, error)
}

type RenovationService struct {
	repo     RenovationRepo
	tickets  TicketRepo
	depts    DepartmentRepo
	storage  storage.ObjectStorage
	notifier jobs.Notifier
}

func NewRenovationService(repo RenovationRepo, tickets TicketRepo, depts DepartmentRepo, st storage.ObjectStorage, notifier jobs.Notifier) *RenovationService {
	return &RenovationService{repo: repo, tickets: tickets, depts: depts, storage: st, notifier: notifier}
}

func generateInvoiceNumber() string {
	n, _ := rand.Int(rand.Reader, big.NewInt(9000))
	return fmt.Sprintf("INV-%d-%04d", time.Now().UTC().Year(), n.Int64()+1000)
}

func (s *RenovationService) ListFeeCatalog(ctx context.Context, renovationType string, onlyActive bool) ([]models.RenovationFeeCatalog, error) {
	return s.repo.ListFeeCatalog(ctx, renovationType, onlyActive)
}

func (s *RenovationService) CreateFeeCatalog(ctx context.Context, pic middlewares.AuthUser, req models.CreateFeeCatalogRequest) (*models.RenovationFeeCatalog, error) {
	f := &models.RenovationFeeCatalog{
		RenovationType:  req.RenovationType,
		ComplexityLevel: req.ComplexityLevel,
		ItemName:        strings.TrimSpace(req.ItemName),
		Description:     strings.TrimSpace(req.Description),
		UnitPriceIDR:    req.UnitPriceIDR,
		IsDeposit:       req.IsDeposit,
		IsActive:        true,
		UpdatedBy:       &pic.ID,
	}
	if err := s.repo.CreateFeeCatalog(ctx, f); err != nil {
		return nil, err
	}
	return f, nil
}

func (s *RenovationService) UpdateFeeCatalog(ctx context.Context, pic middlewares.AuthUser, id uuid.UUID, req models.UpdateFeeCatalogRequest) (*models.RenovationFeeCatalog, error) {
	f, err := s.repo.UpdateFeeCatalog(ctx, id, req, pic.ID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, NewAppError(ErrNotFound, "CATALOG_NOT_FOUND", "Item tarif renovasi tidak ditemukan.")
		}
		return nil, err
	}
	return f, nil
}

// IssueInvoice computes ALL fees strictly on the server from renovation_fee_catalog (Security #3).
// Client supplies ONLY fee_catalog_id and quantity.
func (s *RenovationService) IssueInvoice(ctx context.Context, pic middlewares.AuthUser, ticketID uuid.UUID, req models.IssueInvoiceRequest) (*models.RenovationInvoice, error) {
	t, err := s.tickets.GetTicketByID(ctx, ticketID)
	if err != nil {
		return nil, NewAppError(ErrNotFound, "TICKET_NOT_FOUND", "Tiket tidak ditemukan.")
	}
	if !isRenovationCategory(t.Category) {
		return nil, NewAppError(ErrValidation, "NOT_RENOVATION", "Tagihan hanya dapat diterbitkan untuk tiket Izin Renovasi Minor atau Mayor.")
	}
	if t.Status != models.StatusOpen && t.Status != models.StatusUnderReview {
		return nil, NewAppError(ErrInvalidState, "INVALID_TRANSITION", "Tagihan hanya dapat diterbitkan saat tiket berstatus Baru atau Sedang Direview.")
	}
	if _, err := s.repo.GetInvoiceByTicketID(ctx, ticketID); err == nil {
		return nil, NewAppError(ErrConflict, "INVOICE_EXISTS", "Tagihan untuk tiket renovasi ini sudah pernah diterbitkan.")
	}

	expectedType := models.RenovationMinor
	if t.Category == models.CategoryMajorRenovation {
		expectedType = models.RenovationMajor
	}

	idSet := make(map[uuid.UUID]struct{}, len(req.Items))
	ids := make([]uuid.UUID, 0, len(req.Items))
	for _, item := range req.Items {
		if item.Quantity <= 0 {
			return nil, NewAppError(ErrValidation, "INVALID_QTY", "Kuantitas item tarif harus lebih dari nol.")
		}
		if _, dup := idSet[item.FeeCatalogID]; !dup {
			idSet[item.FeeCatalogID] = struct{}{}
			ids = append(ids, item.FeeCatalogID)
		}
	}

	catalogItems, err := s.repo.GetFeeCatalogByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	catalogMap := make(map[uuid.UUID]models.RenovationFeeCatalog, len(catalogItems))
	for _, c := range catalogItems {
		catalogMap[c.ID] = c
	}

	var subtotalIDR, depositIDR int64
	invItems := make([]models.RenovationInvoiceItem, 0, len(req.Items))
	for _, input := range req.Items {
		cat, ok := catalogMap[input.FeeCatalogID]
		if !ok || !cat.IsActive {
			return nil, NewAppError(ErrValidation, "INVALID_FEE_ITEM", "Salah satu item tarif tidak ditemukan atau sudah nonaktif.")
		}
		if cat.RenovationType != expectedType {
			return nil, NewAppError(ErrValidation, "FEE_TYPE_MISMATCH", fmt.Sprintf("Item '%s' bukan tarif untuk renovasi %s.", cat.ItemName, expectedType))
		}
		lineTotal := cat.UnitPriceIDR * int64(input.Quantity)
		if cat.IsDeposit {
			depositIDR += lineTotal
		} else {
			subtotalIDR += lineTotal
		}
		invItems = append(invItems, models.RenovationInvoiceItem{
			FeeCatalogID:      cat.ID,
			ItemNameSnapshot:  cat.ItemName,
			UnitPriceSnapshot: cat.UnitPriceIDR,
			IsDepositSnapshot: cat.IsDeposit,
			Quantity:          input.Quantity,
			LineTotalIDR:      lineTotal,
		})
	}

	totalIDR := subtotalIDR + depositIDR
	inv := &models.RenovationInvoice{
		TicketID:      t.ID,
		TicketCode:    t.TicketCode,
		TicketTitle:   t.Title,
		ResidentID:    t.ResidentID,
		InvoiceNumber: generateInvoiceNumber(),
		SubtotalIDR:   subtotalIDR,
		DepositIDR:    depositIDR,
		TotalIDR:      totalIDR,
		Status:        models.InvoiceIssued,
		Notes:         strings.TrimSpace(req.Notes),
		IssuedBy:      pic.ID,
	}

	publicNote := fmt.Sprintf("Tagihan izin renovasi %s diterbitkan sebesar Rp %d, menunggu bukti transfer.", inv.InvoiceNumber, inv.TotalIDR)
	if err := s.repo.CreateInvoiceWithItems(ctx, inv, invItems, t.Status, publicNote); err != nil {
		return nil, err
	}

	_ = s.notifier.EnqueueTicketNotification(ctx, jobs.TicketNotificationPayload{
		ToEmail:    t.ResidentEmail,
		TicketCode: t.TicketCode,
		Status:     models.StatusAwaitingPayment,
		Subject:    fmt.Sprintf("[ClusterCare] Tagihan Izin Renovasi %s Diterbitkan", inv.InvoiceNumber),
		Message:    publicNote,
	})
	return inv, nil
}

func (s *RenovationService) ListInvoices(ctx context.Context, user middlewares.AuthUser, status string, page, limit int) ([]models.RenovationInvoice, models.PaginationMeta, error) {
	page, limit, _ = models.ClampPagination(page, limit)
	var residentFilter *uuid.UUID
	if user.Role == models.RoleResident {
		residentFilter = &user.ID
	} else if user.Role != models.RolePIC {
		return nil, models.PaginationMeta{}, NewAppError(ErrForbidden, "FORBIDDEN", "Akses ditolak.")
	}
	items, total, err := s.repo.ListInvoices(ctx, residentFilter, status, page, limit)
	if err != nil {
		return nil, models.PaginationMeta{}, err
	}
	return items, models.BuildPaginationMeta(page, limit, total), nil
}

func (s *RenovationService) UploadPaymentProof(ctx context.Context, resident middlewares.AuthUser, invoiceID uuid.UUID, senderName, transferDate string, fileBytes []byte) (*models.PaymentProof, error) {
	inv, err := s.repo.GetInvoiceByID(ctx, invoiceID)
	if err != nil {
		return nil, NewAppError(ErrNotFound, "INVOICE_NOT_FOUND", "Tagihan tidak ditemukan.")
	}
	if inv.ResidentID != resident.ID {
		return nil, NewAppError(ErrForbidden, "FORBIDDEN", "Anda hanya dapat mengunggah bukti bayar untuk tagihan milik Anda sendiri.")
	}
	if inv.Status != models.InvoiceIssued && inv.Status != models.InvoiceRejected {
		return nil, NewAppError(ErrInvalidState, "INVALID_INVOICE_STATE", "Bukti transfer tidak dapat diunggah untuk status tagihan saat ini.")
	}

	if _, err := time.Parse("2006-01-02", transferDate); err != nil {
		return nil, NewAppError(ErrValidation, "INVALID_DATE", "Format tanggal transfer wajib YYYY-MM-DD.")
	}

	mimeType, ext, err := security.ValidateUpload(fileBytes, security.MaxPhotoSizeBytes, true)
	if err != nil {
		return nil, NewAppError(ErrValidation, "INVALID_FILE", err.Error())
	}

	key := security.GenerateStorageKey("payment-proofs", ext)
	if err := s.storage.Upload(ctx, key, fileBytes, mimeType); err != nil {
		return nil, err
	}

	proof := &models.PaymentProof{
		InvoiceID:     inv.ID,
		UploadedBy:    resident.ID,
		StorageKey:    key,
		MimeType:      mimeType,
		FileSizeBytes: int64(len(fileBytes)),
		TransferDate:  transferDate,
		SenderName:    strings.TrimSpace(senderName),
	}

	note := "Bukti transfer telah diunggah dan sedang diverifikasi oleh PIC."
	if err := s.repo.AddPaymentProof(ctx, proof, inv.TicketID, models.StatusAwaitingPayment, note); err != nil {
		return nil, err
	}
	return proof, nil
}

func (s *RenovationService) VerifyPayment(ctx context.Context, pic middlewares.AuthUser, invoiceID uuid.UUID, req models.VerifyPaymentRequest) error {
	inv, err := s.repo.GetInvoiceByID(ctx, invoiceID)
	if err != nil {
		return NewAppError(ErrNotFound, "INVOICE_NOT_FOUND", "Tagihan tidak ditemukan.")
	}
	if inv.Status != models.InvoiceProofUploaded {
		return NewAppError(ErrInvalidState, "INVALID_INVOICE_STATE", "Tagihan belum memiliki bukti transfer yang menunggu verifikasi.")
	}

	t, err := s.tickets.GetTicketByID(ctx, inv.TicketID)
	if err != nil {
		return err
	}

	if req.Approved {
		nextTicketStatus := models.StatusUnderReview
		note := strings.TrimSpace(req.PublicNote)
		if note == "" {
			note = fmt.Sprintf("Pembayaran tagihan %s telah diverifikasi lunas oleh PIC.", inv.InvoiceNumber)
		}
		var deptID *uuid.UUID
		if req.DepartmentID != nil {
			dept, err := s.depts.GetDepartmentByID(ctx, *req.DepartmentID)
			if err != nil {
				return NewAppError(ErrValidation, "INVALID_DEPARTMENT", "Departemen tujuan tidak ditemukan.")
			}
			deptID = &dept.ID
			nextTicketStatus = models.StatusDispatched
			if strings.TrimSpace(req.PublicNote) == "" {
				note = fmt.Sprintf("Pembayaran %s terverifikasi lunas dan tiket sudah dikirim ke %s.", inv.InvoiceNumber, dept.Name)
			}
		}
		if err := s.repo.VerifyPayment(ctx, inv.ID, inv.TicketID, pic.ID, true, "", t.Status, nextTicketStatus, deptID, note); err != nil {
			return err
		}
		_ = s.notifier.EnqueueTicketNotification(ctx, jobs.TicketNotificationPayload{
			ToEmail:    t.ResidentEmail,
			TicketCode: t.TicketCode,
			Status:     nextTicketStatus,
			Subject:    fmt.Sprintf("[ClusterCare] Pembayaran %s Terverifikasi", inv.InvoiceNumber),
			Message:    note,
		})
		return nil
	}

	reason := strings.TrimSpace(req.RejectionReason)
	if len(reason) < 5 {
		return NewAppError(ErrValidation, "REASON_REQUIRED", "Mohon cantumkan alasan penolakan bukti transfer (minimal 5 karakter).")
	}
	note := fmt.Sprintf("Bukti transfer ditolak: %s. Silakan unggah ulang bukti transfer yang valid.", reason)
	if err := s.repo.VerifyPayment(ctx, inv.ID, inv.TicketID, pic.ID, false, reason, t.Status, models.StatusAwaitingPayment, nil, note); err != nil {
		return err
	}
	_ = s.notifier.EnqueueTicketNotification(ctx, jobs.TicketNotificationPayload{
		ToEmail:    t.ResidentEmail,
		TicketCode: t.TicketCode,
		Status:     models.StatusAwaitingPayment,
		Subject:    fmt.Sprintf("[ClusterCare] Bukti Transfer %s Ditolak", inv.InvoiceNumber),
		Message:    note,
	})
	return nil
}

func (s *RenovationService) GetPaymentProofPresignedURL(ctx context.Context, user middlewares.AuthUser, invoiceID, proofID uuid.UUID) (string, error) {
	inv, err := s.repo.GetInvoiceByID(ctx, invoiceID)
	if err != nil {
		return "", NewAppError(ErrNotFound, "INVOICE_NOT_FOUND", "Tagihan tidak ditemukan.")
	}
	if user.Role != models.RolePIC && inv.ResidentID != user.ID {
		return "", NewAppError(ErrForbidden, "FORBIDDEN", "Anda tidak memiliki izin melihat bukti transfer ini.")
	}
	proof, err := s.repo.GetPaymentProofByID(ctx, invoiceID, proofID)
	if err != nil {
		return "", NewAppError(ErrNotFound, "PROOF_NOT_FOUND", "Bukti transfer tidak ditemukan.")
	}
	return s.storage.PresignedURL(ctx, proof.StorageKey, 10*time.Minute)
}
