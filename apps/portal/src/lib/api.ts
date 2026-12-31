export type ApiReason = { code: string; task_id?: string };
export class ApiError extends Error {
  constructor(public status: number, public code: string, message: string, public reasons: ApiReason[] = []) {
    super(message);
  }
}

type Envelope<T> = { data?: T; error?: { code?: string; message?: string; reasons?: ApiReason[] } };

export async function api<T>(path: string, options: { method?: string; body?: unknown; signal?: AbortSignal } = {}): Promise<T> {
  if (!path.startsWith("/auth/") && !path.startsWith("/organizations/")) throw new Error("Invalid API path");
  const isForm = options.body instanceof FormData;
  const response = await fetch("/backend" + path, {
    method: options.method ?? "GET",
    credentials: "same-origin",
    cache: "no-store",
    signal: options.signal,
    headers: options.body === undefined || isForm ? undefined : { "Content-Type": "application/json" },
    body: options.body === undefined ? undefined : isForm ? options.body as FormData : JSON.stringify(options.body),
  });
  if (response.status === 401 && typeof window !== "undefined") {
    window.dispatchEvent(new Event("vulnsight:session-expired"));
    throw new ApiError(401, "UNAUTHORIZED", "Session expired");
  }
  const payload = await response.json().catch(() => ({})) as Envelope<T>;
  if (!response.ok) throw new ApiError(response.status, payload.error?.code ?? "REQUEST_FAILED", payload.error?.message ?? (response.status === 403 ? "Permission denied" : "Request failed"), payload.error?.reasons ?? []);
  return payload.data as T;
}

export async function download(path: string): Promise<Blob> {
  if (!path.startsWith("/organizations/")) throw new Error("Invalid download path");
  const response = await fetch("/backend" + path, { credentials: "same-origin", cache: "no-store" });
  if (response.status === 401) { window.dispatchEvent(new Event("vulnsight:session-expired")); throw new ApiError(401, "UNAUTHORIZED", "Session expired"); }
  if (!response.ok) throw new ApiError(response.status, "DOWNLOAD_FAILED", "Evidence download denied");
  return response.blob();
}

export function messageOf(error: unknown): string {
  if (error instanceof ApiError) return [error.message, ...error.reasons.map(reason => `${reason.code}${reason.task_id ? ` (${reason.task_id})` : ""}`)].join(" · ");
  return error instanceof Error ? error.message : "Request failed";
}

export function query(values: Record<string, string | number | undefined>): string {
  const params = new URLSearchParams();
  for (const [key, value] of Object.entries(values)) if (value !== undefined && value !== "") params.set(key, String(value));
  return params.size ? "?" + params : "";
}
