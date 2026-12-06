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
let sessionExpired: (() => void) | undefined;

/** Lets the router replace the current URL when a refresh can't restore the session. */
export function onSessionExpired(handler: () => void) {
  sessionExpired = handler;
}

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

function text(value: unknown): string | undefined {
  return typeof value === "string" && value.length > 0 ? value : undefined;
}

function fieldName(value: unknown): string | undefined {
  const name = text(value);
  if (!name) return undefined;
  return (name.startsWith("/") ? name.split("/").filter(Boolean) : [name]).at(
    -1,
  );
}

function legacyFields(value: unknown): FieldErrors {
  const fields: FieldErrors = {};
  for (const [key, messages] of Object.entries(toRecord(value) ?? {})) {
    const values = (Array.isArray(messages) ? messages : [messages])
      .map(text)
      .filter((message): message is string => Boolean(message));
    if (values.length) fields[key] = values;
  }
  return fields;
}

/** RFC 9457 `errors[]`: {field|name|pointer|source.pointer, message|detail|title}. */
function problemFields(value: unknown): FieldErrors {
  const fields: FieldErrors = {};
  if (!Array.isArray(value)) return fields;
  for (const item of value) {
    const record = toRecord(item);
    if (!record) continue;
    const source = toRecord(record.source);
    const name = fieldName(
      record.field ?? record.name ?? record.pointer ?? source?.pointer,
    );
    const message =
      text(record.message) ?? text(record.detail) ?? text(record.title);
    if (name && message) (fields[name] ??= []).push(message);
  }
  return fields;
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
    const legacy = toRecord(envelope?.error);
    const body =
      legacy && Object.keys(legacy).length ? legacy : (envelope ?? {});
    const fields = legacyFields(body.fields);
    for (const [key, messages] of Object.entries(problemFields(body.errors))) {
      fields[key] = [...(fields[key] ?? []), ...messages];
    }
    const type = text(body.type);
    const code =
      text(body.code) ??
      (type ? type.split("/").filter(Boolean).at(-1) : undefined) ??
      "request_failed";
    const message =
      text(body.message) ??
      text(body.detail) ??
      text(body.title) ??
      `Request failed (${response.status})`;
    throw new ApiError(
      response.status,
      code,
      message,
      fields,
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
  if (response.status === 401 && auth && retryOnUnauthorized) {
    if (await refreshOnce()) {
      response = await send(path, options);
    } else {
      sessionExpired?.();
    }
  }
  return parseResponse<T>(response);
}
