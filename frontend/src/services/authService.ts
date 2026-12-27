import { apiFetch } from "./api";
import type { ApiDataResponse, User } from "@/types";

export interface RegisterInput {
  full_name: string;
  email: string;
  phone: string;
  password: string;
  cluster_id: string;
  block: string;
  house_number: string;
}

export const authService = {
  async me(): Promise<User> {
    const res = await apiFetch<ApiDataResponse<User>>("/auth/me");
    return res.data;
  },
  async login(email: string, password: string): Promise<User> {
    const res = await apiFetch<ApiDataResponse<User>>("/auth/login", {
      method: "POST",
      body: JSON.stringify({ email, password }),
    });
    return res.data;
  },
  async register(input: RegisterInput): Promise<User> {
    const res = await apiFetch<ApiDataResponse<User>>("/auth/register", {
      method: "POST",
      body: JSON.stringify(input),
    });
    return res.data;
  },
  async logout(): Promise<void> {
    await apiFetch("/auth/logout", { method: "POST" });
  },
  async forgotPassword(email: string): Promise<{ message: string }> {
    const res = await apiFetch<ApiDataResponse<{ message: string }>>(
      "/auth/forgot-password",
      { method: "POST", body: JSON.stringify({ email }) }
    );
    return res.data;
  },
  async resetPassword(token: string, new_password: string): Promise<{ message: string }> {
    const res = await apiFetch<ApiDataResponse<{ message: string }>>(
      "/auth/reset-password",
      { method: "POST", body: JSON.stringify({ token, new_password }) }
    );
    return res.data;
  },
};
