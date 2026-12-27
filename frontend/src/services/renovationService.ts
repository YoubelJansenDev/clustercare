import { apiFetch } from "./api";
import type {
  ApiDataResponse,
  ApiListResponse,
  ComplexityLevel,
  InvoiceStatus,
  PaymentProof,
  RenovationFeeCatalog,
  RenovationInvoice,
  RenovationType,
} from "@/types";

export const renovationService = {
  async listFeeCatalogAdmin(
    renovationType?: RenovationType | ""
  ): Promise<RenovationFeeCatalog[]> {
    const qs = renovationType ? `?renovation_type=${renovationType}` : "";
    const res = await apiFetch<ApiDataResponse<RenovationFeeCatalog[]>>(
      `/admin/fee-catalog${qs}`
    );
    return res.data;
  },
  async createFeeCatalog(input: {
    renovation_type: RenovationType;
    complexity_level: ComplexityLevel;
    item_name: string;
    description?: string;
    unit_price_idr: number;
    is_deposit: boolean;
  }): Promise<RenovationFeeCatalog> {
    const res = await apiFetch<ApiDataResponse<RenovationFeeCatalog>>(
      "/admin/fee-catalog",
      { method: "POST", body: JSON.stringify(input) }
    );
    return res.data;
  },
  async updateFeeCatalog(
    id: string,
    input: Partial<{
      item_name: string;
      description: string;
      complexity_level: ComplexityLevel;
      unit_price_idr: number;
      is_deposit: boolean;
      is_active: boolean;
    }>
  ): Promise<RenovationFeeCatalog> {
    const res = await apiFetch<ApiDataResponse<RenovationFeeCatalog>>(
      `/admin/fee-catalog/${id}`,
      { method: "PATCH", body: JSON.stringify(input) }
    );
    return res.data;
  },
  // Security #3: sends ONLY catalog IDs and quantities — server calculates all prices & totals
  async issueInvoice(
    ticketId: string,
    items: Array<{ fee_catalog_id: string; quantity: number }>,
    notes = ""
  ): Promise<RenovationInvoice> {
    const res = await apiFetch<ApiDataResponse<RenovationInvoice>>(
      `/admin/tickets/${ticketId}/invoice`,
      { method: "POST", body: JSON.stringify({ items, notes }) }
    );
    return res.data;
  },
  async listResidentInvoices(
    page = 1,
    limit = 20,
    status: InvoiceStatus | "" = ""
  ): Promise<ApiListResponse<RenovationInvoice>> {
    const qs = new URLSearchParams({ page: String(page), limit: String(limit) });
    if (status) qs.set("status", status);
    return apiFetch<ApiListResponse<RenovationInvoice>>(`/invoices?${qs.toString()}`);
  },
  async listAdminInvoices(
    page = 1,
    limit = 20,
    status: InvoiceStatus | "" = ""
  ): Promise<ApiListResponse<RenovationInvoice>> {
    const qs = new URLSearchParams({ page: String(page), limit: String(limit) });
    if (status) qs.set("status", status);
    return apiFetch<ApiListResponse<RenovationInvoice>>(
      `/admin/invoices?${qs.toString()}`
    );
  },
  async uploadPaymentProof(
    invoiceId: string,
    senderName: string,
    transferDate: string,
    file: File
  ): Promise<PaymentProof> {
    const fd = new FormData();
    fd.append("sender_name", senderName);
    fd.append("transfer_date", transferDate);
    fd.append("file", file);
    const res = await apiFetch<ApiDataResponse<PaymentProof>>(
      `/invoices/${invoiceId}/payment-proof`,
      { method: "POST", body: fd }
    );
    return res.data;
  },
  async verifyPayment(
    invoiceId: string,
    input: {
      approved: boolean;
      rejection_reason?: string;
      department_id?: string;
      public_note?: string;
    }
  ): Promise<void> {
    await apiFetch(`/admin/invoices/${invoiceId}/verify`, {
      method: "PATCH",
      body: JSON.stringify(input),
    });
  },
  async getPaymentProofUrl(invoiceId: string, proofId: string): Promise<string> {
    const res = await apiFetch<ApiDataResponse<{ url: string }>>(
      `/invoices/${invoiceId}/payment-proof/${proofId}/url`
    );
    return res.data.url;
  },
};
