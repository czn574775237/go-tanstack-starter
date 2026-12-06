import type { AuthTokens, FieldErrors } from "./types";

export const API_BASE = "/api/v1";

export class ApiError extends Error {
  constructor(
    readonly status: number,
    readonly code: string,
    message: string,
    readonly fields: FieldErrors = {},
    readonly requestId?: string,
    readonly traceId?: string,
  ) {
    super(message);
    this.name = "ApiError";
  }
}

class AccessTokenStore {
  private token: string | null = null;

  get(): string | null {
    return this.token;
  }

  set(token: string | null): void {
    this.token = token;
  }
}

/** Access tokens live in memory only; the refresh token stays in an httpOnly cookie. */
export const accessToken = new AccessTokenStore();

let refreshInFlight: Promise<boolean> | undefined;

export interface ApiResult<T> {
  data: T;
  requestId?: string;
  traceId?: string;
}

export interface RequestOptions {
  method?: string;
  body?: unknown;
  signal?: AbortSignal;
  /** Set false for endpoints that establish a session (login, refresh). */
  auth?: boolean;
  /** Set false to avoid a refresh loop on the refresh/logout endpoints. */
  retryOnUnauthorized?: boolean;
}

function toRecord(value: unknown): Record<string, unknown> | null {
  if (!value || typeof value !== "object" || Array.isArray(value)) return null;
  return Object.fromEntries(Object.entries(value));
}

async function parseResponse<T>(response: Response): Promise<ApiResult<T>> {
  const requestId = response.headers.get("x-request-id") ?? undefined;
  const traceId = response.headers.get("x-trace-id") ?? undefined;
  let payload: unknown = null;
  try {
    payload = await response.json();
  } catch {
    // A non-JSON error still deserves a usable ApiError.
  }

  const envelope = toRecord(payload);
  if (!response.ok) {
    const body = toRecord(envelope?.error) ?? {};
    throw new ApiError(
      response.status,
      typeof body.code === "string" ? body.code : "request_failed",
      typeof body.message === "string"
        ? body.message
        : `Request failed (${response.status})`,
      (toRecord(body.fields) ?? {}) as FieldErrors,
      requestId,
      traceId,
    );
  }

  // Boundary cast: each typed endpoint declares the runtime shape of `data`.
  const data =
    envelope && "data" in envelope ? (envelope.data as T) : (payload as T);
  return { data, requestId, traceId };
}

function send(path: string, options: RequestOptions): Promise<Response> {
  const { method = "GET", body, signal, auth = true } = options;
  const headers = new Headers();
  const token = accessToken.get();
  if (auth && token) headers.set("Authorization", `Bearer ${token}`);
  if (body !== undefined) headers.set("Content-Type", "application/json");
  return fetch(`${API_BASE}${path}`, {
    method,
    headers,
    body: body === undefined ? undefined : JSON.stringify(body),
    credentials: "include",
    signal,
  });
}

/** Refresh at most once per 401 wave; concurrent callers share the in-flight attempt. */
export function refreshOnce(): Promise<boolean> {
  if (refreshInFlight) return refreshInFlight;
  refreshInFlight = (async () => {
    try {
      const response = await fetch(`${API_BASE}/auth/refresh`, {
        method: "POST",
        credentials: "include",
        headers: { "Content-Type": "application/json" },
      });
      if (!response.ok) {
        accessToken.set(null);
        return false;
      }
      const result = await parseResponse<AuthTokens>(response);
      accessToken.set(result.data.access_token);
      return true;
    } catch {
      accessToken.set(null);
      return false;
    }
  })().finally(() => {
    refreshInFlight = undefined;
  });
  return refreshInFlight;
}

export async function request<T>(
  path: string,
  options: RequestOptions = {},
): Promise<ApiResult<T>> {
  const { auth = true, retryOnUnauthorized = true } = options;
  let response = await send(path, options);
  if (
    response.status === 401 &&
    auth &&
    retryOnUnauthorized &&
    (await refreshOnce())
  ) {
    response = await send(path, options);
  }
  return parseResponse<T>(response);
}
