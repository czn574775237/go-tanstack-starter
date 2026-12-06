import { afterEach, describe, expect, it, vi } from "vitest";
import { ApiError, accessToken, refreshOnce, request } from "./client";
import { api } from "./index";

function json(
  body: unknown,
  status = 200,
  headers: Record<string, string> = {},
) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "content-type": "application/json", ...headers },
  });
}
afterEach(() => {
  vi.unstubAllGlobals();
  accessToken.set(null);
});

describe("typed API client", () => {
  it("unwraps the envelope, stores the access token in memory, and sends the refresh cookie", async () => {
    const fetchMock = vi.fn(
      async (input: string | URL | Request, init?: RequestInit) => {
        expect(String(input)).toBe("/api/v1/auth/login");
        expect(init?.credentials).toBe("include");
        expect(JSON.parse(String(init?.body))).toEqual({
          email: "a@example.com",
          password: "pw",
        });
        return json({
          data: {
            access_token: "access-1",
            token_type: "Bearer",
            expires_in: 60,
          },
        });
      },
    );
    vi.stubGlobal("fetch", fetchMock);

    const result = await api.auth.login("a@example.com", "pw");

    expect(result.data.access_token).toBe("access-1");
    expect(accessToken.get()).toBe("access-1");
  });

  it("refreshes exactly once on a 401 and retries with the new token", async () => {
    let meCalls = 0;
    let refreshCalls = 0;
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: string | URL | Request, init?: RequestInit) => {
        const path = String(input);
        if (path === "/api/v1/auth/refresh") {
          refreshCalls++;
          return json({
            data: {
              access_token: "access-2",
              token_type: "Bearer",
              expires_in: 60,
            },
          });
        }
        if (path === "/api/v1/auth/me") {
          meCalls++;
          if (meCalls === 1)
            return json(
              { error: { code: "unauthorized", message: "expired" } },
              401,
            );
          expect(new Headers(init?.headers).get("authorization")).toBe(
            "Bearer access-2",
          );
          return json(
            { data: { id: 1, email: "a@example.com", roles: ["admin"] } },
            200,
            { "x-request-id": "req-1", "x-trace-id": "trace-1" },
          );
        }
        throw new Error(`unexpected path ${path}`);
      }),
    );
    accessToken.set("access-1");

    const result = await api.auth.me();

    expect(result.data.email).toBe("a@example.com");
    expect(result.requestId).toBe("req-1");
    expect(result.traceId).toBe("trace-1");
    expect(accessToken.get()).toBe("access-2");
    expect([meCalls, refreshCalls]).toEqual([2, 1]);
  });

  it("shares one in-flight refresh across concurrent 401s", async () => {
    let refreshCalls = 0;
    const gate = Promise.withResolvers<void>();
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: string | URL | Request) => {
        const path = String(input);
        if (path === "/api/v1/auth/refresh") {
          refreshCalls++;
          await gate.promise;
          return json({
            data: {
              access_token: "shared",
              token_type: "Bearer",
              expires_in: 60,
            },
          });
        }
        return json(
          { error: { code: "unauthorized", message: "expired" } },
          401,
        );
      }),
    );

    const first = request("/auth/me");
    const second = request("/admin/flags");
    await Promise.resolve();
    await Promise.resolve();
    expect(refreshCalls).toBe(1);
    gate.resolve();
    await expect(Promise.all([first, second])).rejects.toBeInstanceOf(ApiError);
    expect(refreshCalls).toBe(1);
  });

  it("maps 422 field errors onto the form fields", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () =>
        json(
          {
            error: {
              code: "validation_failed",
              message: "Check the form",
              fields: { email: ["Enter a valid email"] },
            },
          },
          422,
        ),
      ),
    );

    await expect(api.auth.login("bad", "pw")).rejects.toMatchObject({
      status: 422,
      code: "validation_failed",
      fields: { email: ["Enter a valid email"] },
    });
  });

  it("clears the token when refresh fails", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => json({ error: { code: "unauthorized" } }, 401)),
    );
    accessToken.set("old");
    await expect(refreshOnce()).resolves.toBe(false);
    expect(accessToken.get()).toBeNull();
  });

  it("maps RFC 9457 errors[] onto the same form fields", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () =>
        json(
          {
            type: "https://example.test/problems/validation-failed",
            title: "Validation failed",
            status: 422,
            detail: "Check the form",
            instance: "/api/v1/auth/login",
            errors: [
              { field: "email", message: "Enter a valid email address" },
              {
                source: { pointer: "/data/attributes/password" },
                detail: "Required",
              },
            ],
          },
          422,
        ),
      ),
    );

    await expect(api.auth.login("bad", "pw")).rejects.toMatchObject({
      status: 422,
      code: "validation-failed",
      message: "Check the form",
      fields: {
        email: ["Enter a valid email address"],
        password: ["Required"],
      },
    });
  });
});
