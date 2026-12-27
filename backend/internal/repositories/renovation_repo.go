package repositories

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/clustercare/backend/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RenovationRepository struct {
	pool *pgxpool.Pool
}

func NewRenovationRepository(pool *pgxpool.Pool) *RenovationRepository {
	return &RenovationRepository{pool: pool}
}

func (r *RenovationRepository) ListFeeCatalog(ctx context.Context, renovationType string, onlyActive bool) ([]models.RenovationFeeCatalog, error) {
	var conds []string
	var args []any
	idx := 1
	if onlyActive {
		conds = append(conds, "is_active = TRUE")
	}
	if renovationType != "" {
		conds = append(conds, fmt.Sprintf("renovation_type = $%d", idx))
		args = append(args, renovationType)
		idx++
	}
	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}
	q := fmt.Sprintf(`
		SELECT id, renovation_type, complexity_level, item_name, description, unit_price_idr, is_deposit, is_active, updated_by, updated_at
		FROM renovation_fee_catalog
		%s
		ORDER BY renovation_type ASC, is_deposit ASC, unit_price_idr ASC
	`, where)

	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]models.RenovationFeeCatalog, 0)
	for rows.Next() {
		var f models.RenovationFeeCatalog
		if err := rows.Scan(&f.ID, &f.RenovationType, &f.ComplexityLevel, &f.ItemName, &f.Description,
			&f.UnitPriceIDR, &f.IsDeposit, &f.IsActive, &f.UpdatedBy, &f.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (r *RenovationRepository) GetFeeCatalogByIDs(ctx context.Context, ids []uuid.UUID) ([]models.RenovationFeeCatalog, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, renovation_type, complexity_level, item_name, description, unit_price_idr, is_deposit, is_active, updated_by, updated_at
		FROM renovation_fee_catalog
		WHERE id = ANY($1)
	`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]models.RenovationFeeCatalog, 0, len(ids))
	for rows.Next() {
		var f models.RenovationFeeCatalog
		if err := rows.Scan(&f.ID, &f.RenovationType, &f.ComplexityLevel, &f.ItemName, &f.Description,
			&f.UnitPriceIDR, &f.IsDeposit, &f.IsActive, &f.UpdatedBy, &f.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (r *RenovationRepository) CreateFeeCatalog(ctx context.Context, f *models.RenovationFeeCatalog) error {
	return r.pool.QueryRow(ctx, `
		INSERT INTO renovation_fee_catalog (renovation_type, complexity_level, item_name, description, unit_price_idr, is_deposit, is_active, updated_by)
		VALUES ($1, $2, $3, $4, $5, $6, TRUE, $7)
		RETURNING id, is_active, updated_at
	`, f.RenovationType, f.ComplexityLevel, f.ItemName, f.Description, f.UnitPriceIDR, f.IsDeposit, f.UpdatedBy).
		Scan(&f.ID, &f.IsActive, &f.UpdatedAt)
}

func (r *RenovationRepository) UpdateFeeCatalog(ctx context.Context, id uuid.UUID, req models.UpdateFeeCatalogRequest, updatedBy uuid.UUID) (*models.RenovationFeeCatalog, error) {
	var f models.RenovationFeeCatalog
	err := r.pool.QueryRow(ctx, `
		UPDATE renovation_fee_catalog
		SET item_name = COALESCE($1, item_name),
		    description = COALESCE($2, description),
		    complexity_level = COALESCE($3, complexity_level),
		    unit_price_idr = COALESCE($4, unit_price_idr),
		    is_deposit = COALESCE($5, is_deposit),
		    is_active = COALESCE($6, is_active),
		    updated_by = $7,
		    updated_at = NOW()
		WHERE id = $8
		RETURNING id, renovation_type, complexity_level, item_name, description, unit_price_idr, is_deposit, is_active, updated_by, updated_at
	`, req.ItemName, req.Description, req.ComplexityLevel, req.UnitPriceIDR, req.IsDeposit, req.IsActive, updatedBy, id).
		Scan(&f.ID, &f.RenovationType, &f.ComplexityLevel, &f.ItemName, &f.Description,
			&f.UnitPriceIDR, &f.IsDeposit, &f.IsActive, &f.UpdatedBy, &f.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &f, nil
}

func (r *RenovationRepository) CreateInvoiceWithItems(ctx context.Context, inv *models.RenovationInvoice, items []models.RenovationInvoiceItem, fromStatus, publicNote string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	err = tx.QueryRow(ctx, `
		INSERT INTO renovation_invoices (ticket_id, invoice_number, subtotal_idr, deposit_idr, total_idr, status, notes, issued_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at, updated_at
	`, inv.TicketID, inv.InvoiceNumber, inv.SubtotalIDR, inv.DepositIDR, inv.TotalIDR, inv.Status, inv.Notes, inv.IssuedBy).
		Scan(&inv.ID, &inv.CreatedAt, &inv.UpdatedAt)
	if err != nil {
		return err
	}

	for i := range items {
		items[i].InvoiceID = inv.ID
		if err := tx.QueryRow(ctx, `
			INSERT INTO renovation_invoice_items (invoice_id, fee_catalog_id, item_name_snapshot, unit_price_snapshot, is_deposit_snapshot, quantity, line_total_idr)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			RETURNING id
		`, items[i].InvoiceID, items[i].FeeCatalogID, items[i].ItemNameSnapshot, items[i].UnitPriceSnapshot,
			items[i].IsDepositSnapshot, items[i].Quantity, items[i].LineTotalIDR).Scan(&items[i].ID); err != nil {
			return err
		}
	}
	inv.Items = items

	if _, err := tx.Exec(ctx, `
		UPDATE tickets SET status = $1, assigned_pic_id = $2, updated_at = NOW() WHERE id = $3
	`, models.StatusAwaitingPayment, inv.IssuedBy, inv.TicketID); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO ticket_status_logs (ticket_id, actor_id, from_status, to_status, public_note)
		VALUES ($1, $2, $3, $4, $5)
	`, inv.TicketID, inv.IssuedBy, fromStatus, models.StatusAwaitingPayment, publicNote); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *RenovationRepository) GetInvoiceByTicketID(ctx context.Context, ticketID uuid.UUID) (*models.RenovationInvoice, error) {
	var inv models.RenovationInvoice
	err := r.pool.QueryRow(ctx, `
		SELECT inv.id, inv.ticket_id, t.ticket_code, t.title, t.resident_id, u.full_name,
		       c.name, un.block, un.house_number,
		       inv.invoice_number, inv.subtotal_idr, inv.deposit_idr, inv.total_idr,
		       inv.status, inv.notes, inv.issued_by, inv.verified_by, inv.verified_at,
		       inv.rejection_reason, inv.created_at, inv.updated_at
		FROM renovation_invoices inv
		JOIN tickets t ON t.id = inv.ticket_id
		JOIN users u ON u.id = t.resident_id
		JOIN units un ON un.id = t.unit_id
		JOIN clusters c ON c.id = un.cluster_id
		WHERE inv.ticket_id = $1
	`, ticketID).Scan(
		&inv.ID, &inv.TicketID, &inv.TicketCode, &inv.TicketTitle, &inv.ResidentID, &inv.ResidentName,
		&inv.ClusterName, &inv.Block, &inv.HouseNumber,
		&inv.InvoiceNumber, &inv.SubtotalIDR, &inv.DepositIDR, &inv.TotalIDR,
		&inv.Status, &inv.Notes, &inv.IssuedBy, &inv.VerifiedBy, &inv.VerifiedAt,
		&inv.RejectionReason, &inv.CreatedAt, &inv.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if err := r.populateInvoiceDetails(ctx, &inv); err != nil {
		return nil, err
	}
	return &inv, nil
}

func (r *RenovationRepository) GetInvoiceByID(ctx context.Context, invoiceID uuid.UUID) (*models.RenovationInvoice, error) {
	var inv models.RenovationInvoice
	err := r.pool.QueryRow(ctx, `
		SELECT inv.id, inv.ticket_id, t.ticket_code, t.title, t.resident_id, u.full_name,
		       c.name, un.block, un.house_number,
		       inv.invoice_number, inv.subtotal_idr, inv.deposit_idr, inv.total_idr,
		       inv.status, inv.notes, inv.issued_by, inv.verified_by, inv.verified_at,
		       inv.rejection_reason, inv.created_at, inv.updated_at
		FROM renovation_invoices inv
		JOIN tickets t ON t.id = inv.ticket_id
		JOIN users u ON u.id = t.resident_id
		JOIN units un ON un.id = t.unit_id
		JOIN clusters c ON c.id = un.cluster_id
		WHERE inv.id = $1
	`, invoiceID).Scan(
		&inv.ID, &inv.TicketID, &inv.TicketCode, &inv.TicketTitle, &inv.ResidentID, &inv.ResidentName,
		&inv.ClusterName, &inv.Block, &inv.HouseNumber,
		&inv.InvoiceNumber, &inv.SubtotalIDR, &inv.DepositIDR, &inv.TotalIDR,
		&inv.Status, &inv.Notes, &inv.IssuedBy, &inv.VerifiedBy, &inv.VerifiedAt,
		&inv.RejectionReason, &inv.CreatedAt, &inv.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if err := r.populateInvoiceDetails(ctx, &inv); err != nil {
		return nil, err
	}
	return &inv, nil
}

func (r *RenovationRepository) populateInvoiceDetails(ctx context.Context, inv *models.RenovationInvoice) error {
	itemRows, err := r.pool.Query(ctx, `
		SELECT id, invoice_id, fee_catalog_id, item_name_snapshot, unit_price_snapshot, is_deposit_snapshot, quantity, line_total_idr
		FROM renovation_invoice_items
		WHERE invoice_id = $1
		ORDER BY is_deposit_snapshot ASC, id ASC
	`, inv.ID)
	if err != nil {
		return err
	}
	defer itemRows.Close()

	inv.Items = make([]models.RenovationInvoiceItem, 0)
	for itemRows.Next() {
		var it models.RenovationInvoiceItem
		if err := itemRows.Scan(&it.ID, &it.InvoiceID, &it.FeeCatalogID, &it.ItemNameSnapshot,
			&it.UnitPriceSnapshot, &it.IsDepositSnapshot, &it.Quantity, &it.LineTotalIDR); err != nil {
			return err
		}
		inv.Items = append(inv.Items, it)
	}
	if err := itemRows.Err(); err != nil {
		return err
	}

	proofRows, err := r.pool.Query(ctx, `
		SELECT id, invoice_id, uploaded_by, storage_key, mime_type, file_size_bytes, transfer_date::text, sender_name, created_at
		FROM payment_proofs
		WHERE invoice_id = $1
		ORDER BY created_at DESC
	`, inv.ID)
	if err != nil {
		return err
	}
	defer proofRows.Close()

	inv.PaymentProofs = make([]models.PaymentProof, 0)
	for proofRows.Next() {
		var p models.PaymentProof
		if err := proofRows.Scan(&p.ID, &p.InvoiceID, &p.UploadedBy, &p.StorageKey,
			&p.MimeType, &p.FileSizeBytes, &p.TransferDate, &p.SenderName, &p.CreatedAt); err != nil {
			return err
		}
		inv.PaymentProofs = append(inv.PaymentProofs, p)
	}
	return proofRows.Err()
}

func (r *RenovationRepository) ListInvoices(ctx context.Context, residentID *uuid.UUID, status string, page, limit int) ([]models.RenovationInvoice, int64, error) {
	_, limit, offset := models.ClampPagination(page, limit)
	var conds []string
	var args []any
	idx := 1
	if residentID != nil {
		conds = append(conds, fmt.Sprintf("t.resident_id = $%d", idx))
		args = append(args, *residentID)
		idx++
	}
	if status != "" {
		conds = append(conds, fmt.Sprintf("inv.status = $%d", idx))
		args = append(args, status)
		idx++
	}
	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	var total int64
	if err := r.pool.QueryRow(ctx, fmt.Sprintf(`
		SELECT COUNT(*) FROM renovation_invoices inv JOIN tickets t ON t.id = inv.ticket_id %s
	`, where), args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	q := fmt.Sprintf(`
		SELECT inv.id, inv.ticket_id, t.ticket_code, t.title, t.resident_id, u.full_name,
		       c.name, un.block, un.house_number,
		       inv.invoice_number, inv.subtotal_idr, inv.deposit_idr, inv.total_idr,
		       inv.status, inv.notes, inv.issued_by, inv.verified_by, inv.verified_at,
		       inv.rejection_reason, inv.created_at, inv.updated_at
		FROM renovation_invoices inv
		JOIN tickets t ON t.id = inv.ticket_id
		JOIN users u ON u.id = t.resident_id
		JOIN units un ON un.id = t.unit_id
		JOIN clusters c ON c.id = un.cluster_id
		%s
		ORDER BY inv.created_at DESC
		LIMIT $%d OFFSET $%d
	`, where, idx, idx+1)
	args = append(args, limit, offset)

	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	out := make([]models.RenovationInvoice, 0)
	for rows.Next() {
		var inv models.RenovationInvoice
		if err := rows.Scan(
			&inv.ID, &inv.TicketID, &inv.TicketCode, &inv.TicketTitle, &inv.ResidentID, &inv.ResidentName,
			&inv.ClusterName, &inv.Block, &inv.HouseNumber,
			&inv.InvoiceNumber, &inv.SubtotalIDR, &inv.DepositIDR, &inv.TotalIDR,
			&inv.Status, &inv.Notes, &inv.IssuedBy, &inv.VerifiedBy, &inv.VerifiedAt,
			&inv.RejectionReason, &inv.CreatedAt, &inv.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		out = append(out, inv)
	}
	return out, total, rows.Err()
}

func (r *RenovationRepository) AddPaymentProof(ctx context.Context, p *models.PaymentProof, ticketID uuid.UUID, fromTicketStatus, publicNote string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := tx.QueryRow(ctx, `
		INSERT INTO payment_proofs (invoice_id, uploaded_by, storage_key, mime_type, file_size_bytes, transfer_date, sender_name)
		VALUES ($1, $2, $3, $4, $5, $6::date, $7)
		RETURNING id, created_at
	`, p.InvoiceID, p.UploadedBy, p.StorageKey, p.MimeType, p.FileSizeBytes, p.TransferDate, p.SenderName).
		Scan(&p.ID, &p.CreatedAt); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE renovation_invoices SET status = $1, rejection_reason = NULL, updated_at = NOW() WHERE id = $2
	`, models.InvoiceProofUploaded, p.InvoiceID); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE tickets SET status = $1, updated_at = NOW() WHERE id = $2
	`, models.StatusPaymentVerification, ticketID); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO ticket_status_logs (ticket_id, actor_id, from_status, to_status, public_note)
		VALUES ($1, $2, $3, $4, $5)
	`, ticketID, p.UploadedBy, fromTicketStatus, models.StatusPaymentVerification, publicNote); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *RenovationRepository) VerifyPayment(ctx context.Context, invoiceID, ticketID, picID uuid.UUID, approved bool, rejectionReason, fromTicketStatus, toTicketStatus string, deptID *uuid.UUID, publicNote string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if approved {
		if _, err := tx.Exec(ctx, `
			UPDATE renovation_invoices
			SET status = $1, verified_by = $2, verified_at = NOW(), rejection_reason = NULL, updated_at = NOW()
			WHERE id = $3
		`, models.InvoiceVerified, picID, invoiceID); err != nil {
			return err
		}
	} else {
		reason := strings.TrimSpace(rejectionReason)
		if _, err := tx.Exec(ctx, `
			UPDATE renovation_invoices
			SET status = $1, verified_by = $2, verified_at = NOW(), rejection_reason = $3, updated_at = NOW()
			WHERE id = $4
		`, models.InvoiceRejected, picID, reason, invoiceID); err != nil {
			return err
		}
	}

	if _, err := tx.Exec(ctx, `
		UPDATE tickets
		SET status = $1,
		    assigned_pic_id = $2,
		    assigned_department_id = COALESCE($3, assigned_department_id),
		    updated_at = NOW()
		WHERE id = $4
	`, toTicketStatus, picID, deptID, ticketID); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO ticket_status_logs (ticket_id, actor_id, from_status, to_status, public_note)
		VALUES ($1, $2, $3, $4, $5)
	`, ticketID, picID, fromTicketStatus, toTicketStatus, publicNote); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *RenovationRepository) GetPaymentProofByID(ctx context.Context, invoiceID, proofID uuid.UUID) (*models.PaymentProof, error) {
	var p models.PaymentProof
	err := r.pool.QueryRow(ctx, `
		SELECT id, invoice_id, uploaded_by, storage_key, mime_type, file_size_bytes, transfer_date::text, sender_name, created_at
		FROM payment_proofs
		WHERE id = $1 AND invoice_id = $2
	`, proofID, invoiceID).Scan(&p.ID, &p.InvoiceID, &p.UploadedBy, &p.StorageKey,
		&p.MimeType, &p.FileSizeBytes, &p.TransferDate, &p.SenderName, &p.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &p, nil
}
