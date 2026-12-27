package models

import (
	"time"

	"github.com/google/uuid"
)

// Roles
const (
	RoleResident        = "RESIDENT"
	RolePIC             = "PIC"
	RoleDepartmentStaff = "DEPARTMENT_STAFF"
)

// Ticket categories
const (
	CategoryUnitComplaint   = "UNIT_COMPLAINT"
	CategoryPublicFacility  = "PUBLIC_FACILITY"
	CategoryMinorRenovation = "MINOR_RENOVATION"
	CategoryMajorRenovation = "MAJOR_RENOVATION"
)

// Ticket statuses (10 lifecycle states per docs/PRD.md)
const (
	StatusOpen                        = "OPEN"
	StatusUnderReview                 = "UNDER_REVIEW"
	StatusAwaitingPayment             = "AWAITING_PAYMENT"
	StatusPaymentVerification         = "PAYMENT_VERIFICATION"
	StatusDispatched                  = "DISPATCHED"
	StatusInProgress                  = "IN_PROGRESS"
	StatusPendingResidentConfirmation = "PENDING_RESIDENT_CONFIRMATION"
	StatusCompleted                   = "COMPLETED"
	StatusReopened                    = "REOPENED"
	StatusRejected                    = "REJECTED"
)

// Attachment types
const (
	AttachmentComplaintPhoto = "COMPLAINT_PHOTO"
	AttachmentRenovationPlan = "RENOVATION_PLAN"
	AttachmentWorkProof      = "WORK_PROOF"
	AttachmentReopenProof    = "REOPEN_PROOF"
)

// Renovation types & complexity levels
const (
	RenovationMinor = "MINOR"
	RenovationMajor = "MAJOR"

	ComplexityLow        = "LOW"
	ComplexityMedium     = "MEDIUM"
	ComplexityHigh       = "HIGH"
	ComplexityStructural = "STRUCTURAL"
)

// Invoice statuses
const (
	InvoiceIssued        = "ISSUED"
	InvoiceProofUploaded = "PROOF_UPLOADED"
	InvoiceVerified      = "VERIFIED"
	InvoiceRejected      = "REJECTED"
)

// PaginationMeta is returned on all paginated list endpoints (Security #15).
type PaginationMeta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

// ClampPagination enforces default limit=20 and max limit=50.
func ClampPagination(page, limit int) (int, int, int) {
	if page < 1 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > 50 {
		limit = 50
	}
	offset := (page - 1) * limit
	return page, limit, offset
}

// BuildPaginationMeta calculates total pages safely.
func BuildPaginationMeta(page, limit int, total int64) PaginationMeta {
	totalPages := 0
	if total > 0 && limit > 0 {
		totalPages = int((total + int64(limit) - 1) / int64(limit))
	}
	return PaginationMeta{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}
}

type Cluster struct {
	ID          uuid.UUID `json:"id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	IsActive    bool      `json:"is_active"`
}

type Department struct {
	ID          uuid.UUID `json:"id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	IsActive    bool      `json:"is_active"`
}

type Unit struct {
	ID          uuid.UUID  `json:"id"`
	ClusterID   uuid.UUID  `json:"cluster_id"`
	ClusterName string     `json:"cluster_name,omitempty"`
	Block       string     `json:"block"`
	HouseNumber string     `json:"house_number"`
	ResidentID  *uuid.UUID `json:"resident_id,omitempty"`
}

type User struct {
	ID             uuid.UUID  `json:"id"`
	FullName       string     `json:"full_name"`
	Email          string     `json:"email"`
	Phone          string     `json:"phone"`
	PasswordHash   string     `json:"-"`
	Role           string     `json:"role"`
	DepartmentID   *uuid.UUID `json:"department_id,omitempty"`
	DepartmentName *string    `json:"department_name,omitempty"`
	IsActive       bool       `json:"is_active"`
	Unit           *Unit      `json:"unit,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}

type Ticket struct {
	ID                     uuid.UUID  `json:"id"`
	TicketCode             string     `json:"ticket_code"`
	ResidentID             uuid.UUID  `json:"resident_id"`
	ResidentName           string     `json:"resident_name,omitempty"`
	ResidentEmail          string     `json:"resident_email,omitempty"`
	UnitID                 uuid.UUID  `json:"unit_id"`
	ClusterName            string     `json:"cluster_name,omitempty"`
	Block                  string     `json:"block,omitempty"`
	HouseNumber            string     `json:"house_number,omitempty"`
	Category               string     `json:"category"`
	Title                  string     `json:"title"`
	Description            string     `json:"description"`
	LocationDetail         string     `json:"location_detail"`
	Status                 string     `json:"status"`
	AssignedPICID          *uuid.UUID `json:"assigned_pic_id,omitempty"`
	AssignedDepartmentID   *uuid.UUID `json:"assigned_department_id,omitempty"`
	AssignedDepartmentName *string    `json:"assigned_department_name,omitempty"`
	ResidentRating         *int       `json:"resident_rating,omitempty"`
	ResidentFeedback       *string    `json:"resident_feedback,omitempty"`
	ResidentConfirmedAt    *time.Time `json:"resident_confirmed_at,omitempty"`
	ReopenCount            int        `json:"reopen_count"`
	InvoiceStatus          *string    `json:"invoice_status,omitempty"`
	InvoiceTotalIDR        *int64     `json:"invoice_total_idr,omitempty"`
	CreatedAt              time.Time  `json:"created_at"`
	UpdatedAt              time.Time  `json:"updated_at"`
}

type TicketStatusLog struct {
	ID           uuid.UUID `json:"id"`
	TicketID     uuid.UUID `json:"ticket_id"`
	ActorID      uuid.UUID `json:"actor_id"`
	ActorName    string    `json:"actor_name"`
	ActorRole    string    `json:"actor_role"`
	FromStatus   *string   `json:"from_status,omitempty"`
	ToStatus     string    `json:"to_status"`
	PublicNote   string    `json:"public_note"`
	InternalNote *string   `json:"internal_note,omitempty"` // Stripped for RESIDENT (Security #2)
	CreatedAt    time.Time `json:"created_at"`
}

type TicketAttachment struct {
	ID             uuid.UUID `json:"id"`
	TicketID       uuid.UUID `json:"ticket_id"`
	UploadedBy     uuid.UUID `json:"uploaded_by"`
	AttachmentType string    `json:"attachment_type"`
	StorageKey     string    `json:"-"`
	MimeType       string    `json:"mime_type"`
	FileSizeBytes  int64     `json:"file_size_bytes"`
	CreatedAt      time.Time `json:"created_at"`
}

type TicketDetail struct {
	Ticket      Ticket              `json:"ticket"`
	Logs        []TicketStatusLog   `json:"logs"`
	Attachments []TicketAttachment  `json:"attachments"`
	Invoice     *RenovationInvoice  `json:"invoice,omitempty"`
}

type RenovationFeeCatalog struct {
	ID              uuid.UUID  `json:"id"`
	RenovationType  string     `json:"renovation_type"`
	ComplexityLevel string     `json:"complexity_level"`
	ItemName        string     `json:"item_name"`
	Description     string     `json:"description"`
	UnitPriceIDR    int64      `json:"unit_price_idr"`
	IsDeposit       bool       `json:"is_deposit"`
	IsActive        bool       `json:"is_active"`
	UpdatedBy       *uuid.UUID `json:"updated_by,omitempty"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type RenovationInvoiceItem struct {
	ID                uuid.UUID `json:"id"`
	InvoiceID         uuid.UUID `json:"invoice_id"`
	FeeCatalogID      uuid.UUID `json:"fee_catalog_id"`
	ItemNameSnapshot  string    `json:"item_name_snapshot"`
	UnitPriceSnapshot int64     `json:"unit_price_snapshot"`
	IsDepositSnapshot bool      `json:"is_deposit_snapshot"`
	Quantity          int       `json:"quantity"`
	LineTotalIDR      int64     `json:"line_total_idr"`
}

type PaymentProof struct {
	ID            uuid.UUID `json:"id"`
	InvoiceID     uuid.UUID `json:"invoice_id"`
	UploadedBy    uuid.UUID `json:"uploaded_by"`
	StorageKey    string    `json:"-"`
	MimeType      string    `json:"mime_type"`
	FileSizeBytes int64     `json:"file_size_bytes"`
	TransferDate  string    `json:"transfer_date"`
	SenderName    string    `json:"sender_name"`
	CreatedAt     time.Time `json:"created_at"`
}

type RenovationInvoice struct {
	ID              uuid.UUID               `json:"id"`
	TicketID        uuid.UUID               `json:"ticket_id"`
	TicketCode      string                  `json:"ticket_code,omitempty"`
	TicketTitle     string                  `json:"ticket_title,omitempty"`
	ResidentID      uuid.UUID               `json:"resident_id,omitempty"`
	ResidentName    string                  `json:"resident_name,omitempty"`
	ClusterName     string                  `json:"cluster_name,omitempty"`
	Block           string                  `json:"block,omitempty"`
	HouseNumber     string                  `json:"house_number,omitempty"`
	InvoiceNumber   string                  `json:"invoice_number"`
	SubtotalIDR     int64                   `json:"subtotal_idr"`
	DepositIDR      int64                   `json:"deposit_idr"`
	TotalIDR        int64                   `json:"total_idr"`
	Status          string                  `json:"status"`
	Notes           string                  `json:"notes"`
	IssuedBy        uuid.UUID               `json:"issued_by"`
	VerifiedBy      *uuid.UUID              `json:"verified_by,omitempty"`
	VerifiedAt      *time.Time              `json:"verified_at,omitempty"`
	RejectionReason *string                 `json:"rejection_reason,omitempty"`
	Items           []RenovationInvoiceItem `json:"items,omitempty"`
	PaymentProofs   []PaymentProof          `json:"payment_proofs,omitempty"`
	CreatedAt       time.Time               `json:"created_at"`
	UpdatedAt       time.Time               `json:"updated_at"`
}

type DashboardSummary struct {
	TotalTickets            int64 `json:"total_tickets"`
	OpenOrReview            int64 `json:"open_or_review"`
	AwaitingPaymentOrVerify int64 `json:"awaiting_payment_or_verify"`
	DispatchedOrInProgress  int64 `json:"dispatched_or_in_progress"`
	PendingConfirmation     int64 `json:"pending_confirmation"`
	Reopened                int64 `json:"reopened"`
	Completed               int64 `json:"completed"`
	Rejected                int64 `json:"rejected"`
	PendingInvoiceTotalIDR  int64 `json:"pending_invoice_total_idr"`
}

type TicketFilter struct {
	ResidentID   *uuid.UUID
	DepartmentID *uuid.UUID
	ClusterID    *uuid.UUID
	Category     string
	Status       string
	Search       string
	Page         int
	Limit        int
}

// --- Request DTOs ---

type RegisterRequest struct {
	FullName    string    `json:"full_name" binding:"required,min=2,max=120"`
	Email       string    `json:"email" binding:"required,email,max=160"`
	Phone       string    `json:"phone" binding:"required,min=8,max=32"`
	Password    string    `json:"password" binding:"required,min=8,max=128"`
	ClusterID   uuid.UUID `json:"cluster_id" binding:"required"`
	Block       string    `json:"block" binding:"required,min=1,max=16"`
	HouseNumber string    `json:"house_number" binding:"required,min=1,max=16"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email,max=160"`
	Password string `json:"password" binding:"required,min=1,max=128"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email" binding:"required,email,max=160"`
}

type ResetPasswordRequest struct {
	Token       string `json:"token" binding:"required,min=16,max=256"`
	NewPassword string `json:"new_password" binding:"required,min=8,max=128"`
}

type CreateTicketRequest struct {
	Category       string `json:"category" binding:"required,oneof=UNIT_COMPLAINT PUBLIC_FACILITY MINOR_RENOVATION MAJOR_RENOVATION"`
	Title          string `json:"title" binding:"required,min=5,max=180"`
	Description    string `json:"description" binding:"required,min=10,max=2000"`
	LocationDetail string `json:"location_detail" binding:"max=200"`
}

type ReviewTicketRequest struct {
	PublicNote   string `json:"public_note" binding:"max=500"`
	InternalNote string `json:"internal_note" binding:"max=500"`
}

type DispatchTicketRequest struct {
	DepartmentID uuid.UUID `json:"department_id" binding:"required"`
	PublicNote   string    `json:"public_note" binding:"max=500"`
	InternalNote string    `json:"internal_note" binding:"max=500"`
}

type CompleteTicketRequest struct {
	PublicNote   string `json:"public_note" binding:"max=500"`
	InternalNote string `json:"internal_note" binding:"max=500"`
}

type RejectTicketRequest struct {
	Reason       string `json:"reason" binding:"required,min=5,max=500"`
	InternalNote string `json:"internal_note" binding:"max=500"`
}

type ConfirmResolutionRequest struct {
	IsResolved bool   `json:"is_resolved"`
	Rating     *int   `json:"rating" binding:"omitempty,min=1,max=5"`
	Feedback   string `json:"feedback" binding:"max=500"`
	Reason     string `json:"reason" binding:"max=500"`
}

type DepartmentProgressRequest struct {
	PublicNote   string `json:"public_note" binding:"required,min=3,max=500"`
	InternalNote string `json:"internal_note" binding:"max=500"`
	MarkStarted  bool   `json:"mark_started"`
}

type CreateFeeCatalogRequest struct {
	RenovationType  string `json:"renovation_type" binding:"required,oneof=MINOR MAJOR"`
	ComplexityLevel string `json:"complexity_level" binding:"required,oneof=LOW MEDIUM HIGH STRUCTURAL"`
	ItemName        string `json:"item_name" binding:"required,min=3,max=160"`
	Description     string `json:"description" binding:"max=500"`
	UnitPriceIDR    int64  `json:"unit_price_idr" binding:"min=0,max=1000000000"`
	IsDeposit       bool   `json:"is_deposit"`
}

type UpdateFeeCatalogRequest struct {
	ItemName        *string `json:"item_name" binding:"omitempty,min=3,max=160"`
	Description     *string `json:"description" binding:"omitempty,max=500"`
	ComplexityLevel *string `json:"complexity_level" binding:"omitempty,oneof=LOW MEDIUM HIGH STRUCTURAL"`
	UnitPriceIDR    *int64  `json:"unit_price_idr" binding:"omitempty,min=0,max=1000000000"`
	IsDeposit       *bool   `json:"is_deposit"`
	IsActive        *bool   `json:"is_active"`
}

// IssueInvoiceItemInput intentionally omits price/total fields (Security #3).
type IssueInvoiceItemInput struct {
	FeeCatalogID uuid.UUID `json:"fee_catalog_id" binding:"required"`
	Quantity     int       `json:"quantity" binding:"required,min=1,max=100"`
}

// IssueInvoiceRequest contains ONLY catalog IDs and quantities; server computes all amounts (Security #3).
type IssueInvoiceRequest struct {
	Items []IssueInvoiceItemInput `json:"items" binding:"required,min=1,max=20,dive"`
	Notes string                  `json:"notes" binding:"max=500"`
}

type VerifyPaymentRequest struct {
	Approved        bool       `json:"approved"`
	RejectionReason string     `json:"rejection_reason" binding:"max=500"`
	DepartmentID    *uuid.UUID `json:"department_id"`
	PublicNote      string     `json:"public_note" binding:"max=500"`
}
