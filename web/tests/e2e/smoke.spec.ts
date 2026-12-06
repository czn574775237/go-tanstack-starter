import { mkdir } from "node:fs/promises";
import { resolve } from "node:path";
import { expect, test, type Page } from "@playwright/test";

const headers = {
  "content-type": "application/json",
  "x-request-id": "req-smoke",
  "x-trace-id": "trace-smoke",
};

const payloads: Record<string, unknown> = {
  "/api/v1/auth/login": {
    data: {
      access_token: "smoke-access",
      token_type: "Bearer",
      expires_in: 3600,
    },
  },
  "/api/v1/auth/refresh": {
    data: {
      access_token: "smoke-access",
      token_type: "Bearer",
      expires_in: 3600,
    },
  },
  "/api/v1/auth/me": {
    data: { id: 1, email: "admin@example.com", roles: ["admin"] },
  },
  "/api/v1/admin/metrics": {
    data: { requests: 1284, error_rate: 2.4, p95_ms: 142 },
  },
  "/api/v1/admin/users": {
    data: [
      {
        id: 1,
        email: "admin@example.com",
        name: "Ada",
        roles: ["admin"],
        status: "active",
      },
    ],
  },
  "/api/v1/admin/jobs": {
    data: [
      {
        id: 10,
        name: "Send welcome email",
        queue: "mail",
        status: "queued",
        attempts: 0,
      },
    ],
  },
  "/api/v1/admin/jobs/failed": {
    data: [
      {
        id: 11,
        name: "Sync flags",
        queue: "default",
        status: "failed",
        error: "timeout",
      },
    ],
  },
  "/api/v1/admin/workflows": {
    data: [{ id: 7, name: "Onboarding", status: "running", steps: 4 }],
  },
  "/api/v1/admin/flags": {
    data: [
      {
        key: "admin.dashboard",
        enabled: true,
        description: "Dashboard module",
      },
    ],
  },
};

async function mockApi(
  page: Page,
  rejection: "none" | "legacy" | "rfc9457" = "none",
) {
  await page.route("**/api/v1/**", async (route) => {
    const path = new URL(route.request().url()).pathname;
    if (path === "/api/v1/auth/login" && rejection === "legacy") {
      await route.fulfill({
        status: 422,
        headers,
        body: JSON.stringify({
          error: {
            code: "validation_failed",
            message: "Check the form",
            fields: { email: ["Enter a valid email address"] },
          },
        }),
      });
      return;
    }
    if (path === "/api/v1/auth/login" && rejection === "rfc9457") {
      await route.fulfill({
        status: 422,
        headers: { ...headers, "content-type": "application/problem+json" },
        body: JSON.stringify({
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
        }),
      });
      return;
    }
    const payload = payloads[path];
    await route.fulfill({
      status: payload ? 200 : 404,
      headers,
      body: JSON.stringify(
        payload ?? { error: { code: "not_found", message: "No fixture" } },
      ),
    });
  });
}

test("login reaches the dashboard with live metrics", async ({ page }) => {
  await mockApi(page);
  await page.goto("/login");
  await page.getByLabel("Email").fill("admin@example.com");
  await page.getByLabel("Password").fill("secret");
  await page.getByRole("button", { name: "Sign in" }).click();

  await expect(page.getByRole("heading", { name: "Overview" })).toBeVisible();
  await expect(page.getByText("1,284")).toBeVisible();
  await expect(page.getByText("2.40%")).toBeVisible();
  await expect(page.getByText("142 ms")).toBeVisible();
});

test("422 field errors appear under the matching input", async ({ page }) => {
  await mockApi(page, "legacy");
  await page.goto("/login");
  await page.getByLabel("Email").fill("bad");
  await page.getByLabel("Password").fill("secret");
  await page.getByRole("button", { name: "Sign in" }).click();

  await expect(page.getByText("Enter a valid email address")).toBeVisible();
  await expect(page.getByLabel("Email")).toHaveAttribute(
    "aria-invalid",
    "true",
  );
});

test("RFC 9457 errors[] map to login form fields", async ({ page }) => {
  await mockApi(page, "rfc9457");
  await page.goto("/login");
  await page.getByLabel("Email").fill("bad");
  await page.getByLabel("Password").fill("secret");
  await page.getByRole("button", { name: "Sign in" }).click();

  await expect(page.getByText("Enter a valid email address")).toBeVisible();
  await expect(page.getByText("Required")).toBeVisible();
  await expect(page.getByLabel("Password")).toHaveAttribute(
    "aria-invalid",
    "true",
  );
});

test("keyboard focus is visible on login and admin", async ({ page }) => {
  await mockApi(page);
  await page.goto("/login");
  await expect(page.getByLabel("Email")).toBeVisible();
  await page.locator("body").click({ position: { x: 2, y: 2 } });
  await page.keyboard.press("Tab");
  const email = page.locator(":focus");
  await expect(email).toHaveAttribute("id", "email");
  expect(
    await email.evaluate((el) => getComputedStyle(el).outlineWidth),
  ).not.toBe("0px");

  await page.getByLabel("Email").fill("admin@example.com");
  await page.getByLabel("Password").fill("secret");
  await page.getByRole("button", { name: "Sign in" }).click();
  await expect(page.getByRole("heading", { name: "Overview" })).toBeVisible();
  await page.getByRole("link", { name: "Overview" }).focus();
  await page.keyboard.press("Shift+Tab");
  const skip = page.locator(":focus");
  await expect(skip).toHaveText("Skip to content");
  expect(
    await skip.evaluate((el) => getComputedStyle(el).outlineWidth),
  ).not.toBe("0px");
  await page.keyboard.press("Enter");
  await expect(page).toHaveURL(/#main$/);
});
test("admin routes restore the session and render dark, light and narrow views", async ({
  page,
}) => {
  await mockApi(page);
  await page.setViewportSize({ width: 1440, height: 900 });
  await page.goto("/admin");
  await expect(page.getByRole("heading", { name: "Overview" })).toBeVisible();
  await expect(page.getByText("Sync flags")).toBeVisible();
  await mkdir(resolve(".verify"), { recursive: true });

  await page.screenshot({
    path: resolve(".verify/admin-light.png"),
    fullPage: true,
  });
  await page.getByRole("button", { name: "Switch to dark theme" }).click();
  await expect(page.locator("html")).toHaveClass(/dark/);
  await page.waitForTimeout(250); // let the 150ms color transitions settle
  await page.screenshot({
    path: resolve(".verify/admin-dark.png"),
    fullPage: true,
  });

  await page.getByRole("button", { name: "Switch to light theme" }).click();
  await page.setViewportSize({ width: 390, height: 844 });
  await page.waitForTimeout(250);
  await page.screenshot({
    path: resolve(".verify/admin-narrow.png"),
    fullPage: true,
  });

  await page.getByRole("button", { name: "Open menu" }).click();
  await page.getByRole("link", { name: "Users" }).click();
  await expect(page.getByRole("heading", { name: "Users" })).toBeVisible();
  await expect(page.getByText("admin@example.com")).toBeVisible();
});

test("API demo shows request and trace headers", async ({ page }) => {
  await mockApi(page);
  await page.goto("/demo");
  await page.getByRole("button", { name: "Send request" }).click();
  await expect(page.getByText("req-smoke")).toBeVisible();
  await expect(page.getByText("trace-smoke")).toBeVisible();
  await expect(page.getByText("admin@example.com")).toBeVisible();
});
