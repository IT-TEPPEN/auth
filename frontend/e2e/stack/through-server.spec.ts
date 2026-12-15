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

test("an admin registers an API from the screen, fixing what the server rejects", async ({ page }) => {
  await page.goto("/sign-in");
  await page.getByLabel(/メールアドレス|email/i).fill(adminEmail);
  await page.getByLabel(/パスワード|password/i).fill(adminPassword);
  await page.getByRole("button", { name: /サインイン|sign in/i }).click();
  await expect(page).toHaveURL("/");

  const identifier = `https://e2e-${Date.now()}.example.com/api`;
  await page.goto("/admin/apis");
  await page.getByRole("button", { name: "API を登録" }).click();
  const dialog = page.getByRole("dialog", { name: "API を登録" });
  await dialog.getByLabel(/^識別子/).fill(identifier);
  await dialog.getByLabel("名前", { exact: true }).fill("e2e");
  await dialog.getByRole("button", { name: "スコープを足す" }).click();
  await dialog.getByLabel("スコープ 1 の名前").fill("Read");
  await dialog.getByRole("button", { name: "登録する" }).click();
  await expect(dialog.getByRole("listitem").getByText(/^英小文字で始め/)).toBeVisible();

  await dialog.getByLabel("スコープ 1 の名前").fill("read");
  await dialog.getByRole("button", { name: "登録する" }).click();
  await expect(dialog).toBeHidden();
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
