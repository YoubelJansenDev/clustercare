export type UserRole = "RESIDENT" | "PIC" | "DEPARTMENT_STAFF";

export type TicketCategory =
  | "UNIT_COMPLAINT"
  | "PUBLIC_FACILITY"
  | "MINOR_RENOVATION"
  | "MAJOR_RENOVATION";

export type TicketStatus =
  | "OPEN"
  | "UNDER_REVIEW"
  | "AWAITING_PAYMENT"
  | "PAYMENT_VERIFICATION"
  | "DISPATCHED"
  | "IN_PROGRESS"
  | "PENDING_RESIDENT_CONFIRMATION"
  | "COMPLETED"
  | "REOPENED"
  | "REJECTED";

export type AttachmentType =
  | "COMPLAINT_PHOTO"
  | "RENOVATION_PLAN"
  | "WORK_PROOF"
  | "REOPEN_PROOF";

export type RenovationType = "MINOR" | "MAJOR";
export type ComplexityLevel = "LOW" | "MEDIUM" | "HIGH" | "STRUCTURAL";
export type InvoiceStatus = "ISSUED" | "PROOF_UPLOADED" | "VERIFIED" | "REJECTED";

export interface PaginationMeta {
  page: number;
  limit: number;
  total: number;
  total_pages: number;
}

export interface ApiListResponse<T> {
  data: T[];
  meta: PaginationMeta;
}

export interface ApiDataResponse<T> {
  data: T;
}

export interface Cluster {
  id: string;
  code: string;
  name: string;
  description: string;
  is_active: boolean;
}

export interface Department {
  id: string;
  code: string;
  name: string;
  description: string;
  is_active: boolean;
}

export interface Unit {
  id: string;
  cluster_id: string;
  cluster_name?: string;
  block: string;
  house_number: string;
}

export interface User {
  id: string;
  full_name: string;
  email: string;
  phone: string;
  role: UserRole;
  department_id?: string;
  department_name?: string;
  is_active: boolean;
  unit?: Unit;
  created_at: string;
}

export interface Ticket {
  id: string;
  ticket_code: string;
  resident_id: string;
  resident_name?: string;
  resident_email?: string;
  unit_id: string;
  cluster_name?: string;
  block?: string;
  house_number?: string;
  category: TicketCategory;
  title: string;
  description: string;
  location_detail: string;
  status: TicketStatus;
  assigned_pic_id?: string;
  assigned_department_id?: string;
  assigned_department_name?: string;
  resident_rating?: number;
  resident_feedback?: string;
  resident_confirmed_at?: string;
  reopen_count: number;
  invoice_status?: InvoiceStatus;
  invoice_total_idr?: number;
  created_at: string;
  updated_at: string;
}

export interface TicketStatusLog {
  id: string;
  ticket_id: string;
  actor_id: string;
  actor_name: string;
  actor_role: UserRole;
  from_status?: TicketStatus;
  to_status: TicketStatus;
  public_note: string;
  internal_note?: string;
  created_at: string;
}

export interface TicketAttachment {
  id: string;
  ticket_id: string;
  uploaded_by: string;
  attachment_type: AttachmentType;
  mime_type: string;
  file_size_bytes: number;
  created_at: string;
}

export interface RenovationFeeCatalog {
  id: string;
  renovation_type: RenovationType;
  complexity_level: ComplexityLevel;
  item_name: string;
  description: string;
  unit_price_idr: number;
  is_deposit: boolean;
  is_active: boolean;
  updated_at: string;
}

export interface RenovationInvoiceItem {
  id: string;
  invoice_id: string;
  fee_catalog_id: string;
  item_name_snapshot: string;
  unit_price_snapshot: number;
  is_deposit_snapshot: boolean;
  quantity: number;
  line_total_idr: number;
}

export interface PaymentProof {
  id: string;
  invoice_id: string;
  uploaded_by: string;
  mime_type: string;
  file_size_bytes: number;
  transfer_date: string;
  sender_name: string;
  created_at: string;
}

export interface RenovationInvoice {
  id: string;
  ticket_id: string;
  ticket_code?: string;
  ticket_title?: string;
  resident_id?: string;
  resident_name?: string;
  cluster_name?: string;
  block?: string;
  house_number?: string;
  invoice_number: string;
  subtotal_idr: number;
  deposit_idr: number;
  total_idr: number;
  status: InvoiceStatus;
  notes: string;
  verified_at?: string;
  rejection_reason?: string;
  items?: RenovationInvoiceItem[];
  payment_proofs?: PaymentProof[];
  created_at: string;
  updated_at: string;
}

export interface TicketDetail {
  ticket: Ticket;
  logs: TicketStatusLog[];
  attachments: TicketAttachment[];
  invoice?: RenovationInvoice;
}

export interface DashboardSummary {
  total_tickets: number;
  open_or_review: number;
  awaiting_payment_or_verify: number;
  dispatched_or_in_progress: number;
  pending_confirmation: number;
  reopened: number;
  completed: number;
  rejected: number;
  pending_invoice_total_idr: number;
}
