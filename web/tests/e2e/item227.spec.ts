import { expect, test, type Page } from "@playwright/test";

const headers = { "content-type": "application/json" };

async function mock(page: Page, overrides: Record<string, unknown> = {}) {
  const payloads: Record<string, unknown> = {
    "/api/v1/auth/refresh": {
      data: { access_token: "t", token_type: "Bearer", expires_in: 3600 },
    },
    "/api/v1/auth/login": {
      data: { access_token: "t", token_type: "Bearer", expires_in: 3600 },
    },
    "/api/v1/auth/logout": { data: {} },
    "/api/v1/auth/me": {
      data: { id: 1, email: "admin@example.com", roles: ["admin"] },
    },
    "/api/v1/admin/metrics": {
      data: { requests: 5, error_rate: 0, p95_ms: 1 },
    },
    "/api/v1/admin/jobs": { data: [] },
    "/api/v1/admin/jobs/failed": { data: [] },
    "/api/v1/admin/users": {
      data: [{ id: 1, email: "u@example.com", name: "U", roles: ["admin"] }],
    },
    ...overrides,
  };
  await page.route("**/api/v1/**", async (route) => {
    const path = new URL(route.request().url()).pathname;
    const payload = payloads[path];
    await route.fulfill({
      status: payload ? 200 : 404,
      headers,
      body: JSON.stringify(payload ?? {}),
    });
  });
}

test("admin users renders without a hydration error", async ({ page }) => {
  const errors: string[] = [];
  page.on("console", (message) => {
    if (message.type() === "error") errors.push(message.text());
  });
  page.on("pageerror", (error) => errors.push(error.message));
  await mock(page);
  await page.goto("/admin/users");
  await expect(page.getByRole("heading", { name: "Users" })).toBeVisible();
  await page.waitForTimeout(500);
  expect(errors.filter((message) => /hydrat|#418/i.test(message))).toEqual([]);
});

test("legacy string roles render as badges without crashing", async ({
  page,
}) => {
  await mock(page, {
    "/api/v1/admin/users": {
      data: [
        { id: 1, email: "u@example.com", name: "U", roles: '["admin","user"]' },
      ],
    },
  });
  await page.goto("/admin/users");
  await expect(page.getByRole("heading", { name: "Users" })).toBeVisible();
  await expect(page.getByText("admin", { exact: true })).toBeVisible();
  await expect(page.getByText("user", { exact: true })).toBeVisible();
  await page.screenshot({
    path: "/tmp/item227-after-users.png",
    fullPage: true,
  });
});

test("a render crash keeps the admin shell", async ({ page }) => {
  await mock(page, {
    "/api/v1/admin/users": {
      data: [{ id: 1, email: "u@example.com", name: "U", roles: {} }],
    },
  });
  await page.goto("/admin/users");
  const nav = page.getByRole("navigation", { name: "Admin" });
  await expect(nav.getByRole("link", { name: "Users" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Sign out" })).toBeVisible();
  await expect(page.getByRole("alert")).toContainText("map is not a function");
  await expect(
    page.getByRole("heading", { name: "Something went wrong" }),
  ).toHaveCount(0);
  await page.screenshot({
    path: "/tmp/item227-after-crash.png",
    fullPage: true,
  });
});

test("non-admin has no admin nav and no empty metric cards", async ({
  page,
}) => {
  await mock(page, {
    "/api/v1/auth/me": {
      data: { id: 2, email: "member@example.com", roles: ["user"] },
    },
  });
  await page.goto("/admin");
  await expect(page.getByRole("alert")).toContainText("No admin access");
  const nav = page.getByRole("navigation", { name: "Admin" });
  await expect(nav.getByRole("link", { name: "Users" })).toHaveCount(0);
  await expect(nav.getByRole("link", { name: "Jobs" })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Sign out" })).toBeVisible();
  await expect(page.getByText("Requests", { exact: true })).toHaveCount(0);
  await page.screenshot({
    path: "/tmp/item227-after-nonadmin.png",
    fullPage: true,
  });
});

test("sign out replaces the admin history entry", async ({ page }) => {
  await mock(page);
  await page.goto("/admin/jobs");
  await expect(
    page.getByRole("heading", { name: "Jobs", exact: true }),
  ).toBeVisible();
  await page.getByRole("button", { name: "Sign out" }).click();
  await expect(page).toHaveURL(/\/login$/);
  await page.goBack();
  await expect(page).not.toHaveURL(/\/admin\/jobs/);
});

test("a failed refresh redirects to /login with replace", async ({ page }) => {
  let expired = false;
  await page.route("**/api/v1/**", async (route) => {
    const path = new URL(route.request().url()).pathname;
    if (
      expired &&
      (path === "/api/v1/auth/refresh" || path === "/api/v1/admin/jobs/failed")
    ) {
      await route.fulfill({
        status: 401,
        headers,
        body: JSON.stringify({
          error: { code: "unauthorized", message: "expired" },
        }),
      });
      return;
    }
    const payloads: Record<string, unknown> = {
      "/api/v1/auth/refresh": {
        data: { access_token: "t", token_type: "Bearer", expires_in: 3600 },
      },
      "/api/v1/auth/me": {
        data: { id: 1, email: "admin@example.com", roles: ["admin"] },
      },
      "/api/v1/admin/metrics": {
        data: { requests: 5, error_rate: 0, p95_ms: 1 },
      },
      "/api/v1/admin/jobs": { data: [] },
      "/api/v1/admin/jobs/failed": { data: [] },
    };
    const payload = payloads[path];
    await route.fulfill({
      status: payload ? 200 : 404,
      headers,
      body: JSON.stringify(payload ?? {}),
    });
  });
  await page.goto("/admin");
  await expect(page.getByRole("heading", { name: "Overview" })).toBeVisible();
  expired = true;
  await page.getByRole("link", { name: "Jobs", exact: true }).click();
  await expect(page).toHaveURL(/\/login$/);
});
