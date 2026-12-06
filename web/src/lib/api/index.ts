import { accessToken, refreshOnce, request, type ApiResult } from "./client";
import type {
  AdminFlag,
  AdminJob,
  AdminMetrics,
  AdminUser,
  AdminWorkflow,
  AuthTokens,
  AuthUser,
} from "./types";

/** Sibling Go handlers may wrap lists in a named key; accept both shapes. */
function asList<T>(data: unknown): T[] {
  if (Array.isArray(data)) return data as T[];
  if (data && typeof data === "object") {
    const firstArray = Object.values(data).find(Array.isArray);
    if (firstArray) return firstArray as T[];
  }
  return [];
}

async function list<T>(path: string): Promise<ApiResult<T[]>> {
  const result = await request<unknown>(path);
  return { ...result, data: asList<T>(result.data) };
}

export const api = {
  auth: {
    hasToken: () => accessToken.get() !== null,
    restore: async () => accessToken.get() !== null || refreshOnce(),
    login: async (email: string, password: string) => {
      const result = await request<AuthTokens>("/auth/login", {
        method: "POST",
        body: { email, password },
        auth: false,
      });
      accessToken.set(result.data.access_token);
      return result;
    },
    logout: async () => {
      try {
        await request("/auth/logout", {
          method: "POST",
          retryOnUnauthorized: false,
        });
      } finally {
        accessToken.set(null);
      }
    },
    me: () => request<AuthUser>("/auth/me"),
  },
  admin: {
    metrics: () => request<AdminMetrics>("/admin/metrics"),
    users: () => list<AdminUser>("/admin/users"),
    jobs: () => list<AdminJob>("/admin/jobs"),
    failedJobs: () => list<AdminJob>("/admin/jobs/failed"),
    workflows: () => list<AdminWorkflow>("/admin/workflows"),
    flags: () => list<AdminFlag>("/admin/flags"),
  },
};
