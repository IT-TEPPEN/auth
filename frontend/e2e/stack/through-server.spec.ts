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

test("an owner makes an app and its API on the screen, with the identifier the server issued", async ({ page }) => {
  await page.goto("/sign-in");
  await page.getByLabel(/メールアドレス|email/i).fill(adminEmail);
  await page.getByLabel(/パスワード|password/i).fill(adminPassword);
  await page.getByRole("button", { name: /サインイン|sign in/i }).click();
  await expect(page).toHaveURL("/");

  const name = `e2e-${Date.now()}`;
  await page.goto("/apps?action=create");
  const appForm = page.getByRole("form", { name: "アプリの作成" });
  await appForm.getByLabel("名前").fill(name);
  await appForm.getByRole("button", { name: "作成する" }).click();
  await expect(page.getByRole("heading", { name })).toBeVisible();

  const api = page.getByRole("region", { name: "API" });
  await api.getByRole("button", { name: "API を作る" }).click();
  const apiForm = page.getByRole("form", { name: "API の作成" });
  await apiForm.getByRole("button", { name: "スコープを足す" }).click();
  await apiForm.getByLabel("スコープ 1 の名前").fill("read");
  await apiForm.getByRole("button", { name: "作成する" }).click();

  await expect(api.getByRole("table", { name: "スコープ" })).toContainText("read");
  const listed = await page.request.get("/api/v3/apis");
  const made = (await listed.json()).items.find((a: { name: string }) => a.name === name);
  expect(made.identifier).toBe(`http://localhost:8000/apis/${made.id}`);
  await expect(api.getByText(made.identifier)).toBeVisible();
});

test("the server returns the app for a page path and JSON for the API", async ({ request }) => {
  const pageRes = await request.get("/admin/users");
  expect(pageRes.status()).toBe(200);
  expect(pageRes.headers()["content-type"]).toContain("text/html");

  const apiRes = await request.get("/api/no-such-endpoint");
  expect(apiRes.status()).toBe(404);
  expect(await apiRes.json()).toEqual({ detail: "Not Found" });
});
