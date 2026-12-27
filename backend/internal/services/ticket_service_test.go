package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/clustercare/backend/internal/jobs"
	"github.com/clustercare/backend/internal/middlewares"
	"github.com/clustercare/backend/internal/models"
	"github.com/google/uuid"
)

type fakeTicketRepo struct {
	ticket  *models.Ticket
	logs    []models.TicketStatusLog
	updated string
	reopen  int
}

func (f *fakeTicketRepo) CreateTicket(context.Context, *models.Ticket, string) error { return nil }
func (f *fakeTicketRepo) ListTickets(context.Context, models.TicketFilter) ([]models.Ticket, int64, error) {
	return []models.Ticket{*f.ticket}, 1, nil
}
func (f *fakeTicketRepo) GetTicketByID(_ context.Context, id uuid.UUID) (*models.Ticket, error) {
	if f.ticket != nil && f.ticket.ID == id {
		cp := *f.ticket
		return &cp, nil
	}
	return nil, errors.New("not found")
}
func (f *fakeTicketRepo) ListLogs(context.Context, uuid.UUID) ([]models.TicketStatusLog, error) {
	out := make([]models.TicketStatusLog, len(f.logs))
	copy(out, f.logs)
	return out, nil
}
func (f *fakeTicketRepo) UpdateStatusWithLog(_ context.Context, _ uuid.UUID, _ uuid.UUID, _, toStatus string, _, _ *uuid.UUID, _, _ string) error {
	f.updated = toStatus
	f.ticket.Status = toStatus
	return nil
}
func (f *fakeTicketRepo) ConfirmResolution(_ context.Context, _, _ uuid.UUID, _, toStatus string, isResolved bool, _ *int, _, _ string) error {
	f.updated = toStatus
	f.ticket.Status = toStatus
	if !isResolved {
		f.reopen++
		f.ticket.ReopenCount = f.reopen
	}
	return nil
}
func (f *fakeTicketRepo) AddAttachment(context.Context, *models.TicketAttachment) error { return nil }
func (f *fakeTicketRepo) CountAttachments(context.Context, uuid.UUID) (int, error)     { return 0, nil }
func (f *fakeTicketRepo) ListAttachments(context.Context, uuid.UUID) ([]models.TicketAttachment, error) {
	return nil, nil
}
func (f *fakeTicketRepo) GetAttachmentByID(context.Context, uuid.UUID, uuid.UUID) (*models.TicketAttachment, error) {
	return nil, nil
}
func (f *fakeTicketRepo) GetSummary(context.Context, *uuid.UUID, *uuid.UUID) (*models.DashboardSummary, error) {
	return &models.DashboardSummary{}, nil
}

type fakeDeptRepo struct{ dept *models.Department }

func (d fakeDeptRepo) GetDepartmentByID(context.Context, uuid.UUID) (*models.Department, error) {
	return d.dept, nil
}

type fakeStorage struct{}

func (fakeStorage) Upload(context.Context, string, []byte, string) error { return nil }
func (fakeStorage) PresignedURL(context.Context, string, time.Duration) (string, error) {
	return "https://storage.local/signed", nil
}

func TestTicketService_AntiIDORAndInternalNoteStripping(t *testing.T) {
	ownerID := uuid.New()
	otherResidentID := uuid.New()
	deptAID := uuid.New()
	deptBID := uuid.New()
	secretNote := "Catatan internal rahasia PIC"

	repo := &fakeTicketRepo{
		ticket: &models.Ticket{
			ID:                   uuid.New(),
			ResidentID:           ownerID,
			AssignedDepartmentID: &deptAID,
			Category:             models.CategoryUnitComplaint,
			Status:               models.StatusDispatched,
		},
		logs: []models.TicketStatusLog{
			{ID: uuid.New(), PublicNote: "Sedang dikerjakan", InternalNote: &secretNote},
		},
	}

	svc := NewTicketService(repo, nil, fakeDeptRepo{}, nil, fakeStorage{}, jobs.NoopNotifier{})

	// 1. Other resident MUST be blocked (Anti-IDOR)
	_, err := svc.GetTicketDetail(context.Background(), middlewares.AuthUser{ID: otherResidentID, Role: models.RoleResident}, repo.ticket.ID)
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden for other resident, got %v", err)
	}

	// 2. Owner resident succeeds, but internal_note MUST be stripped
	detail, err := svc.GetTicketDetail(context.Background(), middlewares.AuthUser{ID: ownerID, Role: models.RoleResident}, repo.ticket.ID)
	if err != nil {
		t.Fatalf("unexpected error for owner: %v", err)
	}
	if detail.Logs[0].InternalNote != nil {
		t.Fatalf("internal_note MUST be nil for RESIDENT, got %v", *detail.Logs[0].InternalNote)
	}

	// 3. Other department staff MUST be blocked (Anti-IDOR)
	_, err = svc.GetTicketDetail(context.Background(), middlewares.AuthUser{ID: uuid.New(), Role: models.RoleDepartmentStaff, DepartmentID: &deptBID}, repo.ticket.ID)
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden for other department, got %v", err)
	}

	// 4. Assigned department staff succeeds and sees internal note
	staffDetail, err := svc.GetTicketDetail(context.Background(), middlewares.AuthUser{ID: uuid.New(), Role: models.RoleDepartmentStaff, DepartmentID: &deptAID}, repo.ticket.ID)
	if err != nil || staffDetail.Logs[0].InternalNote == nil {
		t.Fatalf("expected assigned department staff to see internal_note")
	}
}

func TestTicketService_TwoWayConfirmation(t *testing.T) {
	ownerID := uuid.New()
	repo := &fakeTicketRepo{
		ticket: &models.Ticket{
			ID:         uuid.New(),
			ResidentID: ownerID,
			Category:   models.CategoryUnitComplaint,
			Status:     models.StatusPendingResidentConfirmation,
		},
	}
	svc := NewTicketService(repo, nil, fakeDeptRepo{}, nil, fakeStorage{}, jobs.NoopNotifier{})

	// Reopen requires reason
	err := svc.ConfirmResolution(context.Background(), middlewares.AuthUser{ID: ownerID, Role: models.RoleResident}, repo.ticket.ID, models.ConfirmResolutionRequest{IsResolved: false, Reason: ""})
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("expected ErrValidation when reopening without reason, got %v", err)
	}

	// Reopen with valid reason -> REOPENED
	err = svc.ConfirmResolution(context.Background(), middlewares.AuthUser{ID: ownerID, Role: models.RoleResident}, repo.ticket.ID, models.ConfirmResolutionRequest{IsResolved: false, Reason: "Masih menetes saat hujan deras"})
	if err != nil || repo.ticket.Status != models.StatusReopened || repo.ticket.ReopenCount != 1 {
		t.Fatalf("expected REOPENED with count=1, got status=%s count=%d err=%v", repo.ticket.Status, repo.ticket.ReopenCount, err)
	}

	// Confirm resolved -> COMPLETED
	repo.ticket.Status = models.StatusPendingResidentConfirmation
	rating := 5
	err = svc.ConfirmResolution(context.Background(), middlewares.AuthUser{ID: ownerID, Role: models.RoleResident}, repo.ticket.ID, models.ConfirmResolutionRequest{IsResolved: true, Rating: &rating, Feedback: "Rapi dan cepat"})
	if err != nil || repo.ticket.Status != models.StatusCompleted {
		t.Fatalf("expected COMPLETED, got status=%s err=%v", repo.ticket.Status, err)
	}
}
