export interface ApiEnvelope<T> {
  data: T;
}

export type FieldErrors = Record<string, string[]>;

export interface AuthTokens {
  access_token: string;
  token_type: string;
  expires_in: number;
}

export interface AuthUser {
  id: string | number;
  email: string;
  roles: string[];
  name?: string;
}

export interface AdminMetrics {
  requests: number;
  error_rate: number;
  p95_ms: number;
}

export interface AdminUser {
  id: string | number;
  email: string;
  roles?: string[] | string;
  name?: string;
  status?: string;
  created_at?: string;
}

export interface AdminJob {
  id: string | number;
  name?: string;
  queue?: string;
  status?: string;
  attempts?: number;
  created_at?: string;
  error?: string;
}

export interface AdminWorkflow {
  id: string | number;
  name?: string;
  status?: string;
  steps?: number | unknown[];
  updated_at?: string;
}

export interface AdminFlag {
  key: string;
  enabled: boolean;
  description?: string;
}
