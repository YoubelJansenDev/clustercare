package services

import (
	"context"
	"errors"
	"testing"

	"github.com/clustercare/backend/internal/jobs"
	"github.com/clustercare/backend/internal/middlewares"
	"github.com/clustercare/backend/internal/models"
	"github.com/google/uuid"
)

type fakeRenoRepo struct {
	catalog []models.RenovationFeeCatalog
	created *models.RenovationInvoice
}

func (f *fakeRenoRepo) ListFeeCatalog(context.Context, string, bool) ([]models.RenovationFeeCatalog, error) {
	return f.catalog, nil
}
func (f *fakeRenoRepo) GetFeeCatalogByIDs(_ context.Context, ids []uuid.UUID) ([]models.RenovationFeeCatalog, error) {
	var out []models.RenovationFeeCatalog
	for _, id := range ids {
		for _, c := range f.catalog {
			if c.ID == id {
				out = append(out, c)
			}
		}
	}
	return out, nil
}
func (f *fakeRenoRepo) CreateFeeCatalog(context.Context, *models.RenovationFeeCatalog) error { return nil }
func (f *fakeRenoRepo) UpdateFeeCatalog(context.Context, uuid.UUID, models.UpdateFeeCatalogRequest, uuid.UUID) (*models.RenovationFeeCatalog, error) {
	return nil, nil
}
func (f *fakeRenoRepo) CreateInvoiceWithItems(_ context.Context, inv *models.RenovationInvoice, items []models.RenovationInvoiceItem, _, _ string) error {
	inv.Items = items
	f.created = inv
	return nil
}
func (f *fakeRenoRepo) GetInvoiceByTicketID(context.Context, uuid.UUID) (*models.RenovationInvoice, error) {
	if f.created != nil {
		return f.created, nil
	}
	return nil, errors.New("not found")
}
func (f *fakeRenoRepo) GetInvoiceByID(context.Context, uuid.UUID) (*models.RenovationInvoice, error) {
	return f.created, nil
}
func (f *fakeRenoRepo) ListInvoices(context.Context, *uuid.UUID, string, int, int) ([]models.RenovationInvoice, int64, error) {
	return nil, 0, nil
}
func (f *fakeRenoRepo) AddPaymentProof(context.Context, *models.PaymentProof, uuid.UUID, string, string) error {
	return nil
}
func (f *fakeRenoRepo) VerifyPayment(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, bool, string, string, string, *uuid.UUID, string) error {
	return nil
}
func (f *fakeRenoRepo) GetPaymentProofByID(context.Context, uuid.UUID, uuid.UUID) (*models.PaymentProof, error) {
	return nil, nil
}

func TestRenovationService_ServerSidePricingIntegrity(t *testing.T) {
	minorFeeID := uuid.New()
	minorDepositID := uuid.New()
	majorFeeID := uuid.New()

	renoRepo := &fakeRenoRepo{
		catalog: []models.RenovationFeeCatalog{
			{ID: minorFeeID, RenovationType: models.RenovationMinor, ItemName: "Izin Minor Sedang", UnitPriceIDR: 750000, IsDeposit: false, IsActive: true},
			{ID: minorDepositID, RenovationType: models.RenovationMinor, ItemName: "Deposit Kebersihan Minor", UnitPriceIDR: 500000, IsDeposit: true, IsActive: true},
			{ID: majorFeeID, RenovationType: models.RenovationMajor, ItemName: "Izin Mayor Struktural", UnitPriceIDR: 2500000, IsDeposit: false, IsActive: true},
		},
	}
	ticketRepo := &fakeTicketRepo{
		ticket: &models.Ticket{
			ID:       uuid.New(),
			Category: models.CategoryMinorRenovation,
			Status:   models.StatusUnderReview,
		},
	}

	svc := NewRenovationService(renoRepo, ticketRepo, fakeDeptRepo{}, fakeStorage{}, jobs.NoopNotifier{})
	pic := middlewares.AuthUser{ID: uuid.New(), Role: models.RolePIC}

	// Reject mismatched MAJOR fee on MINOR renovation ticket
	_, err := svc.IssueInvoice(context.Background(), pic, ticketRepo.ticket.ID, models.IssueInvoiceRequest{
		Items: []models.IssueInvoiceItemInput{{FeeCatalogID: majorFeeID, Quantity: 1}},
	})
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("expected ErrValidation for mismatched renovation type, got %v", err)
	}

	// Server calculates exact subtotal, deposit, and total from catalog
	inv, err := svc.IssueInvoice(context.Background(), pic, ticketRepo.ticket.ID, models.IssueInvoiceRequest{
		Items: []models.IssueInvoiceItemInput{
			{FeeCatalogID: minorFeeID, Quantity: 1},
			{FeeCatalogID: minorDepositID, Quantity: 1},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error issuing invoice: %v", err)
	}
	if inv.SubtotalIDR != 750000 || inv.DepositIDR != 500000 || inv.TotalIDR != 1250000 {
		t.Fatalf("unexpected server-calculated totals: subtotal=%d deposit=%d total=%d", inv.SubtotalIDR, inv.DepositIDR, inv.TotalIDR)
	}
}
