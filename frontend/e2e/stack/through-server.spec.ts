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

  const api = page.getByRole("region", { name: "API", exact: true });
  await api.getByRole("button", { name: "API を作る" }).click();
  const apiForm = page.getByRole("form", { name: "API の作成" });
  await apiForm.getByRole("button", { name: "スコープを足す" }).click();
  await apiForm.getByLabel("スコープ 1 の名前").fill("read");
  await apiForm.getByLabel("スコープ 1 の許し方").selectOption({ label: "申し込むと許す" });
  await apiForm.getByRole("button", { name: "作成する" }).click();

  await expect(api.getByRole("table", { name: "スコープ" }).getByRole("row", { name: "read 申し込むと許す" })).toBeVisible();
  const listed = await page.request.get("/api/v3/apis");
  const made = (await listed.json()).items.find((a: { name: string }) => a.name === name);
  expect(made.identifier).toBe(`http://localhost:8000/apis/${made.id}`);
  await expect(api.getByText(made.identifier)).toBeVisible();
});

test("an app asks to use the auth app's API and the admin approves it on the admin screen", async ({ page }) => {
  await page.goto("/sign-in");
  await page.getByLabel(/メールアドレス|email/i).fill(adminEmail);
  await page.getByLabel(/パスワード|password/i).fill(adminPassword);
  await page.getByRole("button", { name: /サインイン|sign in/i }).click();
  await expect(page).toHaveURL("/");

  const name = `e2e-grant-${Date.now()}`;
  const app = await page.request.post("/api/v3/apps", { data: { name } });
  expect(app.status()).toBe(201);
  await page.goto(`/apps/${(await app.json()).id}`);
  const using = page.getByRole("region", { name: "使う API" });
  await using.getByLabel("申し込む API").selectOption({ label: "認証アプリ（認証アプリ自身）" });
  await using.getByLabel("申し込むスコープ").selectOption("users:read");
  await using.getByRole("button", { name: "申し込む" }).click();
  await expect(using.getByRole("row", { name: /users:read/ })).toContainText("申し込み中");
  // The auth app approves a scope in the person's own range on request.
  await using.getByLabel("申し込むスコープ").selectOption("own-organization:read");
  await using.getByRole("button", { name: "申し込む" }).click();
  await expect(using.getByRole("row", { name: /own-organization:read/ })).toContainText("許可（申し込むと許す）");

  await page.goto("/admin/apps");
  const requests = page.getByRole("region", { name: "認証アプリ自身の API の申し込み" });
  await requests.getByRole("button", { name: `${name} の users:read（人の代わり）を許す` }).click();
  await expect(requests.getByRole("row", { name: new RegExp(`${name} users:read`) })).toContainText("許可");
});

test("the server returns the app for a page path and JSON for the API", async ({ request }) => {
  const pageRes = await request.get("/admin/users");
  expect(pageRes.status()).toBe(200);
  expect(pageRes.headers()["content-type"]).toContain("text/html");

  const apiRes = await request.get("/api/no-such-endpoint");
  expect(apiRes.status()).toBe(404);
  expect(await apiRes.json()).toEqual({ detail: "Not Found" });
});
