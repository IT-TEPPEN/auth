import { KeyObject, generateKeyPairSync, sign } from "node:crypto";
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

// A client assertion (RFC 7523) signed with a new ES256 key, the public key in the header (ADR-026 §8).
function clientAssertion(appId: string, key: { publicKey: KeyObject; privateKey: KeyObject }) {
  const b64 = (v: object) => Buffer.from(JSON.stringify(v)).toString("base64url");
  const now = Math.floor(Date.now() / 1000);
  const { kty, crv, x, y } = key.publicKey.export({ format: "jwk" });
  const input = `${b64({ alg: "ES256", typ: "JWT", jwk: { kty, crv, x, y } })}.${b64({ iss: appId, sub: appId, aud: "http://localhost:8000", iat: now, exp: now + 60 })}`;
  const signature = sign("sha256", Buffer.from(input), { key: key.privateKey, dsaEncoding: "ieee-p1363" });
  return `${input}.${signature.toString("base64url")}`;
}

test("an app asks for the approval with its key and the admin approves it by the code", async ({ page }) => {
  await page.goto("/sign-in");
  await page.getByLabel(/メールアドレス|email/i).fill(adminEmail);
  await page.getByLabel(/パスワード|password/i).fill(adminPassword);
  await page.getByRole("button", { name: /サインイン|sign in/i }).click();
  await expect(page).toHaveURL("/");

  const name = `e2e-approval-${Date.now()}`;
  const app = await page.request.post("/api/v3/apps", { data: { name } });
  const appId = (await app.json()).id;
  const key = generateKeyPairSync("ec", { namedCurve: "P-256" });
  const form = () => ({
    client_id: appId,
    client_assertion_type: "urn:ietf:params:oauth:client-assertion-type:jwt-bearer",
    client_assertion: clientAssertion(appId, key),
  });
  const asked = await page.request.post("/oauth2/device_authorization", { form: form() });
  expect(asked.status()).toBe(200);
  const { device_code, user_code, verification_uri_complete } = await asked.json();
  expect(verification_uri_complete).toBe(`http://localhost:8000/admin/apps?user_code=${user_code}`);

  page.on("dialog", (dialog) => dialog.accept());
  await page.goto(`/admin/apps?user_code=${user_code}`);
  const request = page.getByRole("region", { name: `申し込み ${user_code}` });
  await expect(request.getByRole("link", { name })).toBeVisible();
  await request.getByRole("button", { name: "承認する" }).click();
  await expect(request).toContainText("承認した");

  const status = await page.request.post("/oauth2/device_authorization/status", { form: { ...form(), device_code } });
  expect(await status.json()).toEqual({ client_id: appId });
  await page.goto(`/apps/${appId}`);
  await expect(page.getByRole("region", { name: "承認", exact: true })).toContainText("承認済み");
});

test("an approved app gets a scope on request, which stops when the app's approval is withdrawn", async ({ page }) => {
  await page.goto("/sign-in");
  await page.getByLabel(/メールアドレス|email/i).fill(adminEmail);
  await page.getByLabel(/パスワード|password/i).fill(adminPassword);
  await page.getByRole("button", { name: /サインイン|sign in/i }).click();
  await expect(page).toHaveURL("/");

  const stamp = Date.now();
  const owner = await page.request.post("/api/v3/apps", { data: { name: `e2e-wiki-${stamp}` } });
  const made = await page.request.post("/api/v3/apis", {
    data: {
      app_id: (await owner.json()).id,
      name: `e2e-wiki-${stamp}`,
      scopes: [{ name: "comment", grant_policy: "on_request_by_approved_app" }],
    },
  });
  expect(made.status()).toBe(201);
  const name = `e2e-approved-${stamp}`;
  const app = await page.request.post("/api/v3/apps", { data: { name } });
  const appId = (await app.json()).id;
  const key = generateKeyPairSync("ec", { namedCurve: "P-256" });
  const asked = await page.request.post("/oauth2/device_authorization", {
    form: {
      client_id: appId,
      client_assertion_type: "urn:ietf:params:oauth:client-assertion-type:jwt-bearer",
      client_assertion: clientAssertion(appId, key),
    },
  });
  const { user_code } = await asked.json();

  page.on("dialog", (dialog) => dialog.accept());
  await page.goto(`/admin/apps?user_code=${user_code}`);
  const request = page.getByRole("region", { name: `申し込み ${user_code}` });
  await request.getByRole("button", { name: "承認する" }).click();
  await expect(request).toContainText("承認した");

  await page.goto(`/apps/${appId}`);
  const using = page.getByRole("region", { name: "使う API" });
  await using.getByLabel("申し込む API").selectOption({ label: `e2e-wiki-${stamp}` });
  await using.getByLabel("申し込むスコープ").selectOption("comment");
  await using.getByRole("button", { name: "申し込む" }).click();
  await expect(using.getByRole("row", { name: /comment/ })).toContainText("許可（承認したアプリ）");

  await page.getByRole("region", { name: "承認", exact: true }).getByRole("button", { name: "承認を外す" }).click();
  await expect(using.getByRole("row", { name: /comment/ })).toContainText("止まっている（アプリの承認がない）");
});

test("an owner of an approved app makes a system user on the app screen and stops it", async ({ page }) => {
  await page.goto("/sign-in");
  await page.getByLabel(/メールアドレス|email/i).fill(adminEmail);
  await page.getByLabel(/パスワード|password/i).fill(adminPassword);
  await page.getByRole("button", { name: /サインイン|sign in/i }).click();
  await expect(page).toHaveURL("/");

  const app = await page.request.post("/api/v3/apps", { data: { name: `e2e-batch-${Date.now()}` } });
  const appId = (await app.json()).id;
  page.on("dialog", (dialog) => dialog.accept());
  await page.goto(`/apps/${appId}`);
  const section = page.getByRole("region", { name: "システムユーザー" });
  await expect(section).toContainText("承認されていないアプリは、システムユーザーを持てません");

  const key = generateKeyPairSync("ec", { namedCurve: "P-256" });
  const asked = await page.request.post("/oauth2/device_authorization", {
    form: {
      client_id: appId,
      client_assertion_type: "urn:ietf:params:oauth:client-assertion-type:jwt-bearer",
      client_assertion: clientAssertion(appId, key),
    },
  });
  const { user_code } = await asked.json();
  expect((await page.request.post(`/api/v3/app-registrations/${user_code}/approve`)).status()).toBe(200);

  await page.goto(`/apps/${appId}`);
  await section.getByLabel("新しいシステムユーザーの名前").fill("nightly");
  await section.getByRole("button", { name: "作る" }).click();
  const nightly = section.getByRole("listitem", { name: "nightly" });
  await expect(nightly).toContainText("・作成者");

  await nightly.getByRole("button", { name: "止める" }).click();
  await expect(nightly).toContainText("止めている");
  await page.reload();
  await expect(section.getByRole("listitem", { name: "nightly" })).toContainText("止めている");
});

test("the server returns the app for a page path and JSON for the API", async ({ request }) => {
  const pageRes = await request.get("/admin/users");
  expect(pageRes.status()).toBe(200);
  expect(pageRes.headers()["content-type"]).toContain("text/html");

  const apiRes = await request.get("/api/no-such-endpoint");
  expect(apiRes.status()).toBe(404);
  expect(await apiRes.json()).toEqual({ detail: "Not Found" });
});
