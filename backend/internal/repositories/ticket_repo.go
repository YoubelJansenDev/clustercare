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

type TicketRepository struct {
	pool *pgxpool.Pool
}

func NewTicketRepository(pool *pgxpool.Pool) *TicketRepository {
	return &TicketRepository{pool: pool}
}

func (r *TicketRepository) CreateTicket(ctx context.Context, t *models.Ticket, initialNote string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	err = tx.QueryRow(ctx, `
		INSERT INTO tickets (ticket_code, resident_id, unit_id, category, title, description, location_detail, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at, updated_at
	`, t.TicketCode, t.ResidentID, t.UnitID, t.Category, t.Title, t.Description, t.LocationDetail, t.Status).
		Scan(&t.ID, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO ticket_status_logs (ticket_id, actor_id, from_status, to_status, public_note)
		VALUES ($1, $2, NULL, $3, $4)
	`, t.ID, t.ResidentID, t.Status, initialNote); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *TicketRepository) ListTickets(ctx context.Context, f models.TicketFilter) ([]models.Ticket, int64, error) {
	page, limit, offset := models.ClampPagination(f.Page, f.Limit)

	var conditions []string
	var args []any
	argIdx := 1

	if f.ResidentID != nil {
		conditions = append(conditions, fmt.Sprintf("t.resident_id = $%d", argIdx))
		args = append(args, *f.ResidentID)
		argIdx++
	}
	if f.DepartmentID != nil {
		conditions = append(conditions, fmt.Sprintf("t.assigned_department_id = $%d", argIdx))
		args = append(args, *f.DepartmentID)
		argIdx++
	}
	if f.ClusterID != nil {
		conditions = append(conditions, fmt.Sprintf("un.cluster_id = $%d", argIdx))
		args = append(args, *f.ClusterID)
		argIdx++
	}
	if f.Category != "" {
		conditions = append(conditions, fmt.Sprintf("t.category = $%d", argIdx))
		args = append(args, f.Category)
		argIdx++
	}
	if f.Status != "" {
		conditions = append(conditions, fmt.Sprintf("t.status = $%d", argIdx))
		args = append(args, f.Status)
		argIdx++
	}
	if s := strings.TrimSpace(f.Search); s != "" {
		conditions = append(conditions, fmt.Sprintf("(t.ticket_code ILIKE $%d OR t.title ILIKE $%d OR u.full_name ILIKE $%d)", argIdx, argIdx, argIdx))
		args = append(args, "%"+s+"%")
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	var total int64
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*)
		FROM tickets t
		JOIN users u ON u.id = t.resident_id
		JOIN units un ON un.id = t.unit_id
		%s
	`, whereClause)
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	listQuery := fmt.Sprintf(`
		SELECT t.id, t.ticket_code, t.resident_id, u.full_name, u.email,
		       t.unit_id, c.name, un.block, un.house_number,
		       t.category, t.title, t.description, t.location_detail, t.status,
		       t.assigned_pic_id, t.assigned_department_id, d.name,
		       t.resident_rating, t.resident_feedback, t.resident_confirmed_at, t.reopen_count,
		       inv.status, inv.total_idr,
		       t.created_at, t.updated_at
		FROM tickets t
		JOIN users u ON u.id = t.resident_id
		JOIN units un ON un.id = t.unit_id
		JOIN clusters c ON c.id = un.cluster_id
		LEFT JOIN departments d ON d.id = t.assigned_department_id
		LEFT JOIN renovation_invoices inv ON inv.ticket_id = t.id
		%s
		ORDER BY t.created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1)

	args = append(args, limit, offset)
	_ = page

	rows, err := r.pool.Query(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	out := make([]models.Ticket, 0)
	for rows.Next() {
		var t models.Ticket
		if err := rows.Scan(
			&t.ID, &t.TicketCode, &t.ResidentID, &t.ResidentName, &t.ResidentEmail,
			&t.UnitID, &t.ClusterName, &t.Block, &t.HouseNumber,
			&t.Category, &t.Title, &t.Description, &t.LocationDetail, &t.Status,
			&t.AssignedPICID, &t.AssignedDepartmentID, &t.AssignedDepartmentName,
			&t.ResidentRating, &t.ResidentFeedback, &t.ResidentConfirmedAt, &t.ReopenCount,
			&t.InvoiceStatus, &t.InvoiceTotalIDR,
			&t.CreatedAt, &t.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		out = append(out, t)
	}
	return out, total, rows.Err()
}

func (r *TicketRepository) GetTicketByID(ctx context.Context, id uuid.UUID) (*models.Ticket, error) {
	var t models.Ticket
	err := r.pool.QueryRow(ctx, `
		SELECT t.id, t.ticket_code, t.resident_id, u.full_name, u.email,
		       t.unit_id, c.name, un.block, un.house_number,
		       t.category, t.title, t.description, t.location_detail, t.status,
		       t.assigned_pic_id, t.assigned_department_id, d.name,
		       t.resident_rating, t.resident_feedback, t.resident_confirmed_at, t.reopen_count,
		       inv.status, inv.total_idr,
		       t.created_at, t.updated_at
		FROM tickets t
		JOIN users u ON u.id = t.resident_id
		JOIN units un ON un.id = t.unit_id
		JOIN clusters c ON c.id = un.cluster_id
		LEFT JOIN departments d ON d.id = t.assigned_department_id
		LEFT JOIN renovation_invoices inv ON inv.ticket_id = t.id
		WHERE t.id = $1
	`, id).Scan(
		&t.ID, &t.TicketCode, &t.ResidentID, &t.ResidentName, &t.ResidentEmail,
		&t.UnitID, &t.ClusterName, &t.Block, &t.HouseNumber,
		&t.Category, &t.Title, &t.Description, &t.LocationDetail, &t.Status,
		&t.AssignedPICID, &t.AssignedDepartmentID, &t.AssignedDepartmentName,
		&t.ResidentRating, &t.ResidentFeedback, &t.ResidentConfirmedAt, &t.ReopenCount,
		&t.InvoiceStatus, &t.InvoiceTotalIDR,
		&t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &t, nil
}

func (r *TicketRepository) ListLogs(ctx context.Context, ticketID uuid.UUID) ([]models.TicketStatusLog, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT l.id, l.ticket_id, l.actor_id, u.full_name, u.role,
		       l.from_status, l.to_status, l.public_note, l.internal_note, l.created_at
		FROM ticket_status_logs l
		JOIN users u ON u.id = l.actor_id
		WHERE l.ticket_id = $1
		ORDER BY l.created_at ASC
	`, ticketID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]models.TicketStatusLog, 0)
	for rows.Next() {
		var l models.TicketStatusLog
		if err := rows.Scan(&l.ID, &l.TicketID, &l.ActorID, &l.ActorName, &l.ActorRole,
			&l.FromStatus, &l.ToStatus, &l.PublicNote, &l.InternalNote, &l.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func (r *TicketRepository) UpdateStatusWithLog(ctx context.Context, ticketID, actorID uuid.UUID, fromStatus, toStatus string, picID, deptID *uuid.UUID, publicNote, internalNote string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `
		UPDATE tickets
		SET status = $1,
		    assigned_pic_id = COALESCE($2, assigned_pic_id),
		    assigned_department_id = COALESCE($3, assigned_department_id),
		    updated_at = NOW()
		WHERE id = $4
	`, toStatus, picID, deptID, ticketID); err != nil {
		return err
	}

	var intNote *string
	if strings.TrimSpace(internalNote) != "" {
		n := strings.TrimSpace(internalNote)
		intNote = &n
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO ticket_status_logs (ticket_id, actor_id, from_status, to_status, public_note, internal_note)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, ticketID, actorID, fromStatus, toStatus, publicNote, intNote); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *TicketRepository) ConfirmResolution(ctx context.Context, ticketID, residentID uuid.UUID, fromStatus, toStatus string, isResolved bool, rating *int, feedback, publicNote string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if isResolved {
		var fb *string
		if strings.TrimSpace(feedback) != "" {
			s := strings.TrimSpace(feedback)
			fb = &s
		}
		if _, err := tx.Exec(ctx, `
			UPDATE tickets
			SET status = $1,
			    resident_rating = $2,
			    resident_feedback = $3,
			    resident_confirmed_at = NOW(),
			    updated_at = NOW()
			WHERE id = $4
		`, toStatus, rating, fb, ticketID); err != nil {
			return err
		}
	} else {
		if _, err := tx.Exec(ctx, `
			UPDATE tickets
			SET status = $1,
			    reopen_count = reopen_count + 1,
			    resident_confirmed_at = NULL,
			    updated_at = NOW()
			WHERE id = $2
		`, toStatus, ticketID); err != nil {
			return err
		}
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO ticket_status_logs (ticket_id, actor_id, from_status, to_status, public_note)
		VALUES ($1, $2, $3, $4, $5)
	`, ticketID, residentID, fromStatus, toStatus, publicNote); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *TicketRepository) AddAttachment(ctx context.Context, a *models.TicketAttachment) error {
	return r.pool.QueryRow(ctx, `
		INSERT INTO ticket_attachments (ticket_id, uploaded_by, attachment_type, storage_key, mime_type, file_size_bytes)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at
	`, a.TicketID, a.UploadedBy, a.AttachmentType, a.StorageKey, a.MimeType, a.FileSizeBytes).
		Scan(&a.ID, &a.CreatedAt)
}

func (r *TicketRepository) CountAttachments(ctx context.Context, ticketID uuid.UUID) (int, error) {
	var count int
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM ticket_attachments WHERE ticket_id = $1`, ticketID).Scan(&count)
	return count, err
}

func (r *TicketRepository) ListAttachments(ctx context.Context, ticketID uuid.UUID) ([]models.TicketAttachment, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, ticket_id, uploaded_by, attachment_type, storage_key, mime_type, file_size_bytes, created_at
		FROM ticket_attachments
		WHERE ticket_id = $1
		ORDER BY created_at ASC
	`, ticketID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]models.TicketAttachment, 0)
	for rows.Next() {
		var a models.TicketAttachment
		if err := rows.Scan(&a.ID, &a.TicketID, &a.UploadedBy, &a.AttachmentType,
			&a.StorageKey, &a.MimeType, &a.FileSizeBytes, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *TicketRepository) GetAttachmentByID(ctx context.Context, ticketID, attachmentID uuid.UUID) (*models.TicketAttachment, error) {
	var a models.TicketAttachment
	err := r.pool.QueryRow(ctx, `
		SELECT id, ticket_id, uploaded_by, attachment_type, storage_key, mime_type, file_size_bytes, created_at
		FROM ticket_attachments
		WHERE id = $1 AND ticket_id = $2
	`, attachmentID, ticketID).Scan(&a.ID, &a.TicketID, &a.UploadedBy, &a.AttachmentType,
		&a.StorageKey, &a.MimeType, &a.FileSizeBytes, &a.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &a, nil
}

func (r *TicketRepository) GetSummary(ctx context.Context, residentID, departmentID *uuid.UUID) (*models.DashboardSummary, error) {
	var conds []string
	var args []any
	idx := 1
	if residentID != nil {
		conds = append(conds, fmt.Sprintf("t.resident_id = $%d", idx))
		args = append(args, *residentID)
		idx++
	}
	if departmentID != nil {
		conds = append(conds, fmt.Sprintf("t.assigned_department_id = $%d", idx))
		args = append(args, *departmentID)
		idx++
	}
	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	var s models.DashboardSummary
	q := fmt.Sprintf(`
		SELECT
			COUNT(*),
			COUNT(*) FILTER (WHERE t.status IN ('OPEN', 'UNDER_REVIEW')),
			COUNT(*) FILTER (WHERE t.status IN ('AWAITING_PAYMENT', 'PAYMENT_VERIFICATION')),
			COUNT(*) FILTER (WHERE t.status IN ('DISPATCHED', 'IN_PROGRESS')),
			COUNT(*) FILTER (WHERE t.status = 'PENDING_RESIDENT_CONFIRMATION'),
			COUNT(*) FILTER (WHERE t.status = 'REOPENED'),
			COUNT(*) FILTER (WHERE t.status = 'COMPLETED'),
			COUNT(*) FILTER (WHERE t.status = 'REJECTED'),
			COALESCE(SUM(inv.total_idr) FILTER (WHERE inv.status IN ('ISSUED', 'PROOF_UPLOADED', 'REJECTED')), 0)
		FROM tickets t
		LEFT JOIN renovation_invoices inv ON inv.ticket_id = t.id
		%s
	`, where)

	err := r.pool.QueryRow(ctx, q, args...).Scan(
		&s.TotalTickets,
		&s.OpenOrReview,
		&s.AwaitingPaymentOrVerify,
		&s.DispatchedOrInProgress,
		&s.PendingConfirmation,
		&s.Reopened,
		&s.Completed,
		&s.Rejected,
		&s.PendingInvoiceTotalIDR,
	)
	if err != nil {
		return nil, err
	}
	return &s, nil
}
