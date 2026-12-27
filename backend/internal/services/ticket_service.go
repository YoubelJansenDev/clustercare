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

type TicketRepo interface {
	CreateTicket(ctx context.Context, t *models.Ticket, initialNote string) error
	ListTickets(ctx context.Context, f models.TicketFilter) ([]models.Ticket, int64, error)
	GetTicketByID(ctx context.Context, id uuid.UUID) (*models.Ticket, error)
	ListLogs(ctx context.Context, ticketID uuid.UUID) ([]models.TicketStatusLog, error)
	UpdateStatusWithLog(ctx context.Context, ticketID, actorID uuid.UUID, fromStatus, toStatus string, picID, deptID *uuid.UUID, publicNote, internalNote string) error
	ConfirmResolution(ctx context.Context, ticketID, residentID uuid.UUID, fromStatus, toStatus string, isResolved bool, rating *int, feedback, publicNote string) error
	AddAttachment(ctx context.Context, a *models.TicketAttachment) error
	CountAttachments(ctx context.Context, ticketID uuid.UUID) (int, error)
	ListAttachments(ctx context.Context, ticketID uuid.UUID) ([]models.TicketAttachment, error)
	GetAttachmentByID(ctx context.Context, ticketID, attachmentID uuid.UUID) (*models.TicketAttachment, error)
	GetSummary(ctx context.Context, residentID, departmentID *uuid.UUID) (*models.DashboardSummary, error)
}

type DepartmentRepo interface {
	GetDepartmentByID(ctx context.Context, id uuid.UUID) (*models.Department, error)
}

type InvoiceLookupRepo interface {
	GetInvoiceByTicketID(ctx context.Context, ticketID uuid.UUID) (*models.RenovationInvoice, error)
}

type TicketService struct {
	tickets  TicketRepo
	users    UserRepo
	depts    DepartmentRepo
	invoices InvoiceLookupRepo
	storage  storage.ObjectStorage
	notifier jobs.Notifier
}

func NewTicketService(tickets TicketRepo, users UserRepo, depts DepartmentRepo, invoices InvoiceLookupRepo, st storage.ObjectStorage, notifier jobs.Notifier) *TicketService {
	return &TicketService{
		tickets:  tickets,
		users:    users,
		depts:    depts,
		invoices: invoices,
		storage:  st,
		notifier: notifier,
	}
}

func isRenovationCategory(cat string) bool {
	return cat == models.CategoryMinorRenovation || cat == models.CategoryMajorRenovation
}

func generateTicketCode() string {
	n, _ := rand.Int(rand.Reader, big.NewInt(9000))
	return fmt.Sprintf("TKT-%d-%04d", time.Now().UTC().Year(), n.Int64()+1000)
}

// authorizeTicketAccess enforces strict Object-Level Authorization / Anti-IDOR (Security #2).
func authorizeTicketAccess(user middlewares.AuthUser, t *models.Ticket) error {
	switch user.Role {
	case models.RolePIC:
		return nil
	case models.RoleResident:
		if t.ResidentID != user.ID {
			return NewAppError(ErrForbidden, "FORBIDDEN", "Anda tidak memiliki akses ke tiket ini.")
		}
		return nil
	case models.RoleDepartmentStaff:
		if user.DepartmentID == nil || t.AssignedDepartmentID == nil || *t.AssignedDepartmentID != *user.DepartmentID {
			return NewAppError(ErrForbidden, "FORBIDDEN", "Tiket ini tidak didisposisikan ke departemen Anda.")
		}
		return nil
	default:
		return NewAppError(ErrForbidden, "FORBIDDEN", "Akses ditolak.")
	}
}

func (s *TicketService) CreateTicket(ctx context.Context, user middlewares.AuthUser, req models.CreateTicketRequest) (*models.Ticket, error) {
	if user.Role != models.RoleResident {
		return nil, NewAppError(ErrForbidden, "FORBIDDEN", "Hanya penghuni yang dapat membuat tiket.")
	}
	u, err := s.users.FindByIDWithUnit(ctx, user.ID)
	if err != nil || u.Unit == nil {
		return nil, NewAppError(ErrValidation, "UNIT_NOT_FOUND", "Data unit rumah Anda belum terhubung. Hubungi pengelola cluster.")
	}

	t := &models.Ticket{
		TicketCode:     generateTicketCode(),
		ResidentID:     user.ID,
		UnitID:         u.Unit.ID,
		ClusterName:    u.Unit.ClusterName,
		Block:          u.Unit.Block,
		HouseNumber:    u.Unit.HouseNumber,
		ResidentName:   u.FullName,
		Category:       req.Category,
		Title:          strings.TrimSpace(req.Title),
		Description:    strings.TrimSpace(req.Description),
		LocationDetail: strings.TrimSpace(req.LocationDetail),
		Status:         models.StatusOpen,
	}

	initialNote := "Tiket diterima dan menunggu peninjauan oleh PIC."
	if err := s.tickets.CreateTicket(ctx, t, initialNote); err != nil {
		return nil, err
	}

	_ = s.notifier.EnqueueTicketNotification(ctx, jobs.TicketNotificationPayload{
		ToEmail:    u.Email,
		TicketCode: t.TicketCode,
		Status:     t.Status,
		Subject:    fmt.Sprintf("[ClusterCare] Tiket %s Diterima", t.TicketCode),
		Message:    initialNote,
	})
	return t, nil
}

func (s *TicketService) ListTickets(ctx context.Context, f models.TicketFilter) ([]models.Ticket, models.PaginationMeta, error) {
	page, limit, _ := models.ClampPagination(f.Page, f.Limit)
	f.Page, f.Limit = page, limit
	items, total, err := s.tickets.ListTickets(ctx, f)
	if err != nil {
		return nil, models.PaginationMeta{}, err
	}
	return items, models.BuildPaginationMeta(page, limit, total), nil
}

func (s *TicketService) GetTicketDetail(ctx context.Context, user middlewares.AuthUser, ticketID uuid.UUID) (*models.TicketDetail, error) {
	t, err := s.tickets.GetTicketByID(ctx, ticketID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, NewAppError(ErrNotFound, "TICKET_NOT_FOUND", "Tiket tidak ditemukan.")
		}
		return nil, err
	}
	if err := authorizeTicketAccess(user, t); err != nil {
		return nil, err
	}

	logs, err := s.tickets.ListLogs(ctx, ticketID)
	if err != nil {
		return nil, err
	}
	// Strip internal notes from RESIDENT responses (Security #2)
	if user.Role == models.RoleResident {
		for i := range logs {
			logs[i].InternalNote = nil
		}
	}

	attachments, err := s.tickets.ListAttachments(ctx, ticketID)
	if err != nil {
		return nil, err
	}

	var inv *models.RenovationInvoice
	if s.invoices != nil && isRenovationCategory(t.Category) {
		foundInv, err := s.invoices.GetInvoiceByTicketID(ctx, ticketID)
		if err == nil {
			inv = foundInv
		}
	}

	return &models.TicketDetail{
		Ticket:      *t,
		Logs:        logs,
		Attachments: attachments,
		Invoice:     inv,
	}, nil
}

func (s *TicketService) ReviewTicket(ctx context.Context, pic middlewares.AuthUser, ticketID uuid.UUID, req models.ReviewTicketRequest) error {
	t, err := s.tickets.GetTicketByID(ctx, ticketID)
	if err != nil {
		return NewAppError(ErrNotFound, "TICKET_NOT_FOUND", "Tiket tidak ditemukan.")
	}
	if t.Status != models.StatusOpen && t.Status != models.StatusReopened {
		return NewAppError(ErrInvalidState, "INVALID_TRANSITION", "Hanya tiket berstatus Baru atau Dibuka Ulang yang dapat ditinjau.")
	}

	note := strings.TrimSpace(req.PublicNote)
	if note == "" {
		note = "Tiket Anda sedang direview oleh PIC."
	}
	if err := s.tickets.UpdateStatusWithLog(ctx, t.ID, pic.ID, t.Status, models.StatusUnderReview, &pic.ID, nil, note, req.InternalNote); err != nil {
		return err
	}
	_ = s.notifier.EnqueueTicketNotification(ctx, jobs.TicketNotificationPayload{
		ToEmail:    t.ResidentEmail,
		TicketCode: t.TicketCode,
		Status:     models.StatusUnderReview,
		Subject:    fmt.Sprintf("[ClusterCare] Pembaruan Status Tiket %s", t.TicketCode),
		Message:    note,
	})
	return nil
}

func (s *TicketService) DispatchTicket(ctx context.Context, pic middlewares.AuthUser, ticketID uuid.UUID, req models.DispatchTicketRequest) error {
	t, err := s.tickets.GetTicketByID(ctx, ticketID)
	if err != nil {
		return NewAppError(ErrNotFound, "TICKET_NOT_FOUND", "Tiket tidak ditemukan.")
	}
	switch t.Status {
	case models.StatusOpen, models.StatusUnderReview, models.StatusReopened, models.StatusDispatched:
	default:
		return NewAppError(ErrInvalidState, "INVALID_TRANSITION", "Tiket pada status saat ini belum dapat dikirim ke departemen.")
	}

	// Enforce verified payment before dispatching renovation tickets
	if isRenovationCategory(t.Category) {
		if s.invoices == nil {
			return NewAppError(ErrInvalidState, "PAYMENT_REQUIRED", "Tagihan izin renovasi wajib diverifikasi lunas sebelum disposisi.")
		}
		inv, err := s.invoices.GetInvoiceByTicketID(ctx, t.ID)
		if err != nil || inv.Status != models.InvoiceVerified {
			return NewAppError(ErrInvalidState, "PAYMENT_REQUIRED", "Izin renovasi belum memiliki tagihan terverifikasi lunas. Terbitkan tagihan dan verifikasi pembayaran terlebih dahulu.")
		}
	}

	dept, err := s.depts.GetDepartmentByID(ctx, req.DepartmentID)
	if err != nil {
		return NewAppError(ErrValidation, "INVALID_DEPARTMENT", "Departemen tujuan tidak ditemukan.")
	}

	note := strings.TrimSpace(req.PublicNote)
	if note == "" {
		note = fmt.Sprintf("Tiket Anda sudah dikirim ke departemen terkait (%s).", dept.Name)
	}
	if err := s.tickets.UpdateStatusWithLog(ctx, t.ID, pic.ID, t.Status, models.StatusDispatched, &pic.ID, &dept.ID, note, req.InternalNote); err != nil {
		return err
	}
	_ = s.notifier.EnqueueTicketNotification(ctx, jobs.TicketNotificationPayload{
		ToEmail:    t.ResidentEmail,
		TicketCode: t.TicketCode,
		Status:     models.StatusDispatched,
		Subject:    fmt.Sprintf("[ClusterCare] Tiket %s Diteruskan ke %s", t.TicketCode, dept.Name),
		Message:    note,
	})
	return nil
}

func (s *TicketService) CompleteTicket(ctx context.Context, pic middlewares.AuthUser, ticketID uuid.UUID, req models.CompleteTicketRequest) error {
	t, err := s.tickets.GetTicketByID(ctx, ticketID)
	if err != nil {
		return NewAppError(ErrNotFound, "TICKET_NOT_FOUND", "Tiket tidak ditemukan.")
	}
	if t.Status != models.StatusInProgress && t.Status != models.StatusDispatched && t.Status != models.StatusReopened {
		return NewAppError(ErrInvalidState, "INVALID_TRANSITION", "Tiket belum dalam proses pengerjaan sehingga belum dapat ditandai selesai.")
	}

	note := strings.TrimSpace(req.PublicNote)
	if note == "" {
		note = "Pekerjaan dinyatakan selesai oleh PIC, menunggu konfirmasi Anda."
	}
	if err := s.tickets.UpdateStatusWithLog(ctx, t.ID, pic.ID, t.Status, models.StatusPendingResidentConfirmation, &pic.ID, nil, note, req.InternalNote); err != nil {
		return err
	}
	_ = s.notifier.EnqueueTicketNotification(ctx, jobs.TicketNotificationPayload{
		ToEmail:    t.ResidentEmail,
		TicketCode: t.TicketCode,
		Status:     models.StatusPendingResidentConfirmation,
		Subject:    fmt.Sprintf("[ClusterCare] Mohon Konfirmasi Penyelesaian Tiket %s", t.TicketCode),
		Message:    note,
	})
	return nil
}

func (s *TicketService) RejectTicket(ctx context.Context, pic middlewares.AuthUser, ticketID uuid.UUID, req models.RejectTicketRequest) error {
	t, err := s.tickets.GetTicketByID(ctx, ticketID)
	if err != nil {
		return NewAppError(ErrNotFound, "TICKET_NOT_FOUND", "Tiket tidak ditemukan.")
	}
	if t.Status == models.StatusCompleted || t.Status == models.StatusRejected {
		return NewAppError(ErrInvalidState, "INVALID_TRANSITION", "Tiket yang sudah selesai atau ditolak tidak dapat diubah.")
	}

	note := fmt.Sprintf("Pengajuan ditolak: %s", strings.TrimSpace(req.Reason))
	if err := s.tickets.UpdateStatusWithLog(ctx, t.ID, pic.ID, t.Status, models.StatusRejected, &pic.ID, nil, note, req.InternalNote); err != nil {
		return err
	}
	_ = s.notifier.EnqueueTicketNotification(ctx, jobs.TicketNotificationPayload{
		ToEmail:    t.ResidentEmail,
		TicketCode: t.TicketCode,
		Status:     models.StatusRejected,
		Subject:    fmt.Sprintf("[ClusterCare] Tiket %s Ditolak", t.TicketCode),
		Message:    note,
	})
	return nil
}

func (s *TicketService) ConfirmResolution(ctx context.Context, resident middlewares.AuthUser, ticketID uuid.UUID, req models.ConfirmResolutionRequest) error {
	t, err := s.tickets.GetTicketByID(ctx, ticketID)
	if err != nil {
		return NewAppError(ErrNotFound, "TICKET_NOT_FOUND", "Tiket tidak ditemukan.")
	}
	if t.ResidentID != resident.ID {
		return NewAppError(ErrForbidden, "FORBIDDEN", "Anda hanya dapat mengonfirmasi tiket milik Anda sendiri.")
	}
	if t.Status != models.StatusPendingResidentConfirmation {
		return NewAppError(ErrInvalidState, "INVALID_TRANSITION", "Tiket belum menunggu konfirmasi penyelesaian dari Anda.")
	}

	if req.IsResolved {
		note := "Selesai dan terverifikasi oleh penghuni."
		if fb := strings.TrimSpace(req.Feedback); fb != "" {
			note = fmt.Sprintf("Selesai dan terverifikasi oleh penghuni: %s", fb)
		}
		return s.tickets.ConfirmResolution(ctx, t.ID, resident.ID, t.Status, models.StatusCompleted, true, req.Rating, req.Feedback, note)
	}

	reason := strings.TrimSpace(req.Reason)
	if len(reason) < 5 {
		return NewAppError(ErrValidation, "REASON_REQUIRED", "Mohon jelaskan alasan mengapa pekerjaan belum beres (minimal 5 karakter).")
	}
	note := fmt.Sprintf("Penghuni melaporkan pekerjaan belum beres: %s", reason)
	return s.tickets.ConfirmResolution(ctx, t.ID, resident.ID, t.Status, models.StatusReopened, false, nil, "", note)
}

func (s *TicketService) UpdateDepartmentProgress(ctx context.Context, staff middlewares.AuthUser, ticketID uuid.UUID, req models.DepartmentProgressRequest) error {
	if staff.Role != models.RoleDepartmentStaff || staff.DepartmentID == nil {
		return NewAppError(ErrForbidden, "FORBIDDEN", "Akses khusus staf departemen.")
	}
	t, err := s.tickets.GetTicketByID(ctx, ticketID)
	if err != nil {
		return NewAppError(ErrNotFound, "TICKET_NOT_FOUND", "Tiket tidak ditemukan.")
	}
	if err := authorizeTicketAccess(staff, t); err != nil {
		return err
	}
	if t.Status != models.StatusDispatched && t.Status != models.StatusInProgress && t.Status != models.StatusReopened {
		return NewAppError(ErrInvalidState, "INVALID_TRANSITION", "Progres hanya dapat diperbarui saat tiket berada di departemen.")
	}

	nextStatus := t.Status
	if req.MarkStarted || t.Status == models.StatusDispatched || t.Status == models.StatusReopened {
		nextStatus = models.StatusInProgress
	}
	return s.tickets.UpdateStatusWithLog(ctx, t.ID, staff.ID, t.Status, nextStatus, nil, nil, strings.TrimSpace(req.PublicNote), req.InternalNote)
}

func (s *TicketService) UploadAttachment(ctx context.Context, user middlewares.AuthUser, ticketID uuid.UUID, attType string, fileBytes []byte) (*models.TicketAttachment, error) {
	t, err := s.tickets.GetTicketByID(ctx, ticketID)
	if err != nil {
		return nil, NewAppError(ErrNotFound, "TICKET_NOT_FOUND", "Tiket tidak ditemukan.")
	}
	if err := authorizeTicketAccess(user, t); err != nil {
		return nil, err
	}

	count, err := s.tickets.CountAttachments(ctx, ticketID)
	if err != nil {
		return nil, err
	}
	if count >= security.MaxAttachmentsPerTicket {
		return nil, NewAppError(ErrValidation, "MAX_ATTACHMENTS", fmt.Sprintf("Maksimal %d lampiran per tiket.", security.MaxAttachmentsPerTicket))
	}

	maxBytes := security.MaxPhotoSizeBytes
	allowPDF := false
	switch attType {
	case models.AttachmentRenovationPlan:
		maxBytes = security.MaxRenovationPlanSizeBytes
		allowPDF = true
	case models.AttachmentWorkProof:
		if user.Role == models.RoleResident {
			return nil, NewAppError(ErrForbidden, "FORBIDDEN", "Bukti pengerjaan hanya dapat diunggah oleh staf departemen atau PIC.")
		}
	case models.AttachmentComplaintPhoto, models.AttachmentReopenProof:
	default:
		attType = models.AttachmentComplaintPhoto
	}

	mimeType, ext, err := security.ValidateUpload(fileBytes, maxBytes, allowPDF)
	if err != nil {
		return nil, NewAppError(ErrValidation, "INVALID_FILE", err.Error())
	}

	key := security.GenerateStorageKey("tickets", ext)
	if err := s.storage.Upload(ctx, key, fileBytes, mimeType); err != nil {
		return nil, err
	}

	att := &models.TicketAttachment{
		TicketID:       t.ID,
		UploadedBy:     user.ID,
		AttachmentType: attType,
		StorageKey:     key,
		MimeType:       mimeType,
		FileSizeBytes:  int64(len(fileBytes)),
	}
	if err := s.tickets.AddAttachment(ctx, att); err != nil {
		return nil, err
	}
	return att, nil
}

func (s *TicketService) GetAttachmentPresignedURL(ctx context.Context, user middlewares.AuthUser, ticketID, attachmentID uuid.UUID) (string, error) {
	t, err := s.tickets.GetTicketByID(ctx, ticketID)
	if err != nil {
		return "", NewAppError(ErrNotFound, "TICKET_NOT_FOUND", "Tiket tidak ditemukan.")
	}
	if err := authorizeTicketAccess(user, t); err != nil {
		return "", err
	}
	att, err := s.tickets.GetAttachmentByID(ctx, ticketID, attachmentID)
	if err != nil {
		return "", NewAppError(ErrNotFound, "ATTACHMENT_NOT_FOUND", "Lampiran tidak ditemukan.")
	}
	return s.storage.PresignedURL(ctx, att.StorageKey, 10*time.Minute)
}

func (s *TicketService) GetSummary(ctx context.Context, user middlewares.AuthUser) (*models.DashboardSummary, error) {
	switch user.Role {
	case models.RoleResident:
		return s.tickets.GetSummary(ctx, &user.ID, nil)
	case models.RoleDepartmentStaff:
		return s.tickets.GetSummary(ctx, nil, user.DepartmentID)
	case models.RolePIC:
		return s.tickets.GetSummary(ctx, nil, nil)
	default:
		return nil, NewAppError(ErrForbidden, "FORBIDDEN", "Akses ditolak.")
	}
}
