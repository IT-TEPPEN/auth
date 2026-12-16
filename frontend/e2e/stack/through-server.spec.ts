import { expect, test } from "@playwright/test";

// The built app served by the Go server, with its database: the whole way through.
const adminEmail = process.env.E2E_ADMIN_EMAIL ?? "admin@example.com";
const adminPassword = process.env.E2E_ADMIN_PASSWORD ?? "admin-password";

test("an admin signs in, adds an organization and signs out", async ({ page }) => {
  await page.goto("/sign-in");
  await page.getByLabel(/メールアドレス|email/i).fill(adminEmail);
  await page.getByLabel(/パスワード|password/i).fill(adminPassword);
  await page.getByRole("button", { name: /サインイン|sign in/i }).click();
  await expect(page).toHaveURL("/");

  const name = `e2e-${Date.now()}`;
  const created = await page.request.post("/api/organizations", { data: { name } });
  expect(created.status()).toBe(201);
  await page.goto("/admin/organizations");
  await expect(page.getByText(name)).toBeVisible();

  const signOut = await page.request.delete("/api/auth/sign-in");
  expect(signOut.status()).toBe(204);
  await page.goto("/management-session");
  await expect(page).toHaveURL(/\/sign-in/);
});

test("the API made for an app shows on the screen with the identifier the server issued", async ({ page }) => {
  await page.goto("/sign-in");
  await page.getByLabel(/メールアドレス|email/i).fill(adminEmail);
  await page.getByLabel(/パスワード|password/i).fill(adminPassword);
  await page.getByRole("button", { name: /サインイン|sign in/i }).click();
  await expect(page).toHaveURL("/");

  const app = await page.request.post("/api/v3/apps", { data: { name: `e2e-${Date.now()}` } });
  expect(app.status()).toBe(201);
  const appId = (await app.json()).id;
  const api = await page.request.post("/api/v3/apis", { data: { app_id: appId, name: "e2e", scopes: [{ name: "read" }] } });
  expect(api.status()).toBe(201);
  const { id, identifier } = await api.json();
  expect(identifier).toBe(`http://localhost:8000/apis/${id}`);

  await page.goto("/admin/apis");
  await expect(page.getByRole("row").filter({ hasText: identifier })).toContainText("read");
});

test("the server returns the app for a page path and JSON for the API", async ({ request }) => {
  const pageRes = await request.get("/admin/users");
  expect(pageRes.status()).toBe(200);
  expect(pageRes.headers()["content-type"]).toContain("text/html");

  const apiRes = await request.get("/api/no-such-endpoint");
  expect(apiRes.status()).toBe(404);
  expect(await apiRes.json()).toEqual({ detail: "Not Found" });
});
