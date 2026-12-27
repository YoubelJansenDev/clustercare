import { apiFetch } from "./api";
import type {
  Cluster,
  Department,
  ApiDataResponse,
  RenovationFeeCatalog,
  RenovationType,
} from "@/types";

export const masterService = {
  async listClusters(): Promise<Cluster[]> {
    const res = await apiFetch<ApiDataResponse<Cluster[]>>("/master/clusters");
    return res.data;
  },
  async listDepartments(): Promise<Department[]> {
    const res = await apiFetch<ApiDataResponse<Department[]>>(
      "/master/departments"
    );
    return res.data;
  },
  async listActiveFeeCatalog(
    renovationType?: RenovationType
  ): Promise<RenovationFeeCatalog[]> {
    const qs = renovationType ? `?renovation_type=${renovationType}` : "";
    const res = await apiFetch<ApiDataResponse<RenovationFeeCatalog[]>>(
      `/master/fee-catalog${qs}`
    );
    return res.data;
  },
};
