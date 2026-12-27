import { apiFetch } from "./api";
import type {
  ApiDataResponse,
  ApiListResponse,
  AttachmentType,
  DashboardSummary,
  Ticket,
  TicketAttachment,
  TicketCategory,
  TicketDetail,
  TicketStatus,
} from "@/types";

export interface TicketListParams {
  page?: number;
  limit?: number;
  category?: TicketCategory | "";
  status?: TicketStatus | "";
  cluster_id?: string;
  department_id?: string;
  search?: string;
}

function toQuery(params: TicketListParams): string {
  const qs = new URLSearchParams();
  if (params.page) qs.set("page", String(params.page));
  if (params.limit) qs.set("limit", String(params.limit));
  if (params.category) qs.set("category", params.category);
  if (params.status) qs.set("status", params.status);
  if (params.cluster_id) qs.set("cluster_id", params.cluster_id);
  if (params.department_id) qs.set("department_id", params.department_id);
  if (params.search) qs.set("search", params.search);
  const str = qs.toString();
  return str ? `?${str}` : "";
}

export const ticketService = {
  async summary(scope: "resident" | "admin" | "department"): Promise<DashboardSummary> {
    const path =
      scope === "admin"
        ? "/admin/dashboard/summary"
        : scope === "department"
        ? "/department/dashboard/summary"
        : "/dashboard/summary";
    const res = await apiFetch<ApiDataResponse<DashboardSummary>>(path);
    return res.data;
  },
  async listResident(params: TicketListParams = {}): Promise<ApiListResponse<Ticket>> {
    return apiFetch<ApiListResponse<Ticket>>(`/tickets${toQuery(params)}`);
  },
  async listAdmin(params: TicketListParams = {}): Promise<ApiListResponse<Ticket>> {
    return apiFetch<ApiListResponse<Ticket>>(`/admin/tickets${toQuery(params)}`);
  },
  async listDepartment(params: TicketListParams = {}): Promise<ApiListResponse<Ticket>> {
    return apiFetch<ApiListResponse<Ticket>>(`/department/tickets${toQuery(params)}`);
  },
  async getDetail(id: string): Promise<TicketDetail> {
    const res = await apiFetch<ApiDataResponse<TicketDetail>>(`/tickets/${id}`);
    return res.data;
  },
  async create(input: {
    category: TicketCategory;
    title: string;
    description: string;
    location_detail?: string;
  }): Promise<Ticket> {
    const res = await apiFetch<ApiDataResponse<Ticket>>("/tickets", {
      method: "POST",
      body: JSON.stringify(input),
    });
    return res.data;
  },
  async uploadAttachment(
    ticketId: string,
    file: File,
    attachmentType: AttachmentType
  ): Promise<TicketAttachment> {
    const fd = new FormData();
    fd.append("file", file);
    fd.append("attachment_type", attachmentType);
    const res = await apiFetch<ApiDataResponse<TicketAttachment>>(
      `/tickets/${ticketId}/attachments`,
      { method: "POST", body: fd }
    );
    return res.data;
  },
  async uploadWorkProof(ticketId: string, file: File): Promise<TicketAttachment> {
    const fd = new FormData();
    fd.append("file", file);
    const res = await apiFetch<ApiDataResponse<TicketAttachment>>(
      `/department/tickets/${ticketId}/work-proof`,
      { method: "POST", body: fd }
    );
    return res.data;
  },
  async getAttachmentUrl(ticketId: string, attachmentId: string): Promise<string> {
    const res = await apiFetch<ApiDataResponse<{ url: string }>>(
      `/tickets/${ticketId}/attachments/${attachmentId}/url`
    );
    return res.data.url;
  },
  async confirm(
    ticketId: string,
    input: { is_resolved: boolean; rating?: number; feedback?: string; reason?: string }
  ): Promise<void> {
    await apiFetch(`/tickets/${ticketId}/confirm`, {
      method: "POST",
      body: JSON.stringify(input),
    });
  },
  async review(ticketId: string, public_note = "", internal_note = ""): Promise<void> {
    await apiFetch(`/admin/tickets/${ticketId}/review`, {
      method: "PATCH",
      body: JSON.stringify({ public_note, internal_note }),
    });
  },
  async dispatch(
    ticketId: string,
    department_id: string,
    public_note = "",
    internal_note = ""
  ): Promise<void> {
    await apiFetch(`/admin/tickets/${ticketId}/dispatch`, {
      method: "PATCH",
      body: JSON.stringify({ department_id, public_note, internal_note }),
    });
  },
  async complete(ticketId: string, public_note = "", internal_note = ""): Promise<void> {
    await apiFetch(`/admin/tickets/${ticketId}/complete`, {
      method: "PATCH",
      body: JSON.stringify({ public_note, internal_note }),
    });
  },
  async reject(ticketId: string, reason: string, internal_note = ""): Promise<void> {
    await apiFetch(`/admin/tickets/${ticketId}/reject`, {
      method: "PATCH",
      body: JSON.stringify({ reason, internal_note }),
    });
  },
  async updateDepartmentProgress(
    ticketId: string,
    public_note: string,
    internal_note = "",
    mark_started = true
  ): Promise<void> {
    await apiFetch(`/department/tickets/${ticketId}/progress`, {
      method: "PATCH",
      body: JSON.stringify({ public_note, internal_note, mark_started }),
    });
  },
};
