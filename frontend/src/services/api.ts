export class ApiError extends Error {
  code: string;
  status: number;

  constructor(message: string, code = "API_ERROR", status = 400) {
    super(message);
    this.name = "ApiError";
    this.code = code;
    this.status = status;
  }
}

let cachedCsrfToken: string | null = null;

function readCookie(name: string): string | null {
  if (typeof document === "undefined") return null;
  const parts = document.cookie.split(";").map((c) => c.trim());
  for (const part of parts) {
    if (part.startsWith(`${name}=`)) {
      return decodeURIComponent(part.slice(name.length + 1));
    }
  }
  return null;
}

export async function ensureCsrfToken(force = false): Promise<string> {
  if (!force) {
    const cookieVal = readCookie("clustercare_csrf");
    if (cookieVal) {
      cachedCsrfToken = cookieVal;
      return cookieVal;
    }
    if (cachedCsrfToken) return cachedCsrfToken;
  }
  const res = await fetch("/api/v1/auth/csrf", {
    method: "GET",
    credentials: "include",
    cache: "no-store",
  });
  if (!res.ok) {
    throw new ApiError("Gagal menyiapkan token keamanan sesi.", "CSRF_ERROR", res.status);
  }
  const json = (await res.json()) as { data?: { csrf_token?: string } };
  const token = json.data?.csrf_token || readCookie("clustercare_csrf") || "";
  cachedCsrfToken = token;
  return token;
}

export async function apiFetch<T>(
  path: string,
  options: RequestInit = {}
): Promise<T> {
  const method = (options.method || "GET").toUpperCase();
  const isMutating = !["GET", "HEAD", "OPTIONS"].includes(method);

  const headers = new Headers(options.headers);
  if (isMutating) {
    const token = await ensureCsrfToken();
    headers.set("X-CSRF-Token", token);
  }

  const isFormData = options.body instanceof FormData;
  if (!isFormData && options.body && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }

  const res = await fetch(`/api/v1${path}`, {
    ...options,
    method,
    headers,
    credentials: "include",
    cache: "no-store",
  });

  if (res.status === 403 && isMutating) {
    const text = await res.clone().text();
    if (text.includes("CSRF_INVALID")) {
      const fresh = await ensureCsrfToken(true);
      headers.set("X-CSRF-Token", fresh);
      const retry = await fetch(`/api/v1${path}`, {
        ...options,
        method,
        headers,
        credentials: "include",
        cache: "no-store",
      });
      return parseResponse<T>(retry);
    }
  }

  return parseResponse<T>(res);
}

async function parseResponse<T>(res: Response): Promise<T> {
  const contentType = res.headers.get("content-type") || "";
  const isJSON = contentType.includes("application/json");
  const payload = isJSON ? await res.json() : null;

  if (!res.ok) {
    const msg =
      payload?.error?.message ||
      "Terjadi kendala saat menghubungi server. Silakan coba lagi.";
    const code = payload?.error?.code || "REQUEST_FAILED";
    throw new ApiError(msg, code, res.status);
  }
  return payload as T;
}
