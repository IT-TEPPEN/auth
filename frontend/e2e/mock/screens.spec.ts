import { expect, test } from "@playwright/test";

// The screens on the fake /api (src/mocks). ?mock-role= chooses who is signed in.

test("an admin moves between the admin menus with the tabs", async ({ page }) => {
  await page.goto("/admin?mock-role=admin");
  await expect(page).toHaveURL("/admin/users");
  await expect(page.getByText("yamada@example.com")).toBeVisible();

  const tabs = page.getByRole("navigation", { name: "管理者メニュー" });
  await tabs.getByRole("link", { name: "組織" }).click();
  await expect(page.getByText("大阪支社")).toBeVisible();
  await tabs.getByRole("link", { name: "連携サイト" }).click();
  await expect(page.getByText("https://wiki.example.com/")).toBeVisible();
  await tabs.getByRole("link", { name: "アプリ" }).click();
  await expect(page.getByText("https://auth.example.com/api", { exact: true })).toBeVisible();
  await tabs.getByRole("link", { name: "ユーザー" }).click();
  await expect(page.getByRole("heading", { name: "ユーザー" })).toBeVisible();
  await expect(page.getByText("yamada@example.com")).toBeVisible();
});

test("an admin reads the audit log and downloads it as CSV", async ({ page }) => {
  await page.goto("/admin?mock-role=admin");
  await page.getByRole("link", { name: "監査ログ" }).click();
  await expect(page.getByText("users:deactivate")).toBeVisible();

  await page.getByPlaceholder("列を選んで絞り込む").click();
  await page.locator('[id="teppen:react-ui:select-box:option:result"]').click();
  await page.getByRole("radio", { name: "失敗" }).check();
  await page.getByRole("button", { name: "追加" }).click();
  await expect(page.getByText("失敗（incorrect_password）")).toBeVisible();
  await expect(page.getByText("users:deactivate")).toBeHidden();

  await page.getByRole("row").filter({ hasText: "失敗（incorrect_password）" }).getByRole("button", { name: "詳細を開く" }).click();
  await expect(page.getByText("リクエスト ID")).toBeVisible();

  const download = page.waitForEvent("download");
  await page.getByRole("button", { name: "CSV で書き出す" }).click();
  expect((await download).suggestedFilename()).toBe("audit-events-mock.csv");
});

test("an admin deactivates a user and finds them in the deactivated list", async ({ page }) => {
  page.on("dialog", (dialog) => dialog.accept());
  await page.goto("/admin/users?mock-role=admin");

  const row = page.getByRole("row").filter({ hasText: "yamada@example.com" });
  await row.getByRole("button", { name: "無効にする" }).click();
  await expect(page.getByText("yamada@example.com")).toBeHidden();

  await page.getByRole("tab", { name: /^無効/ }).click();
  await expect(page.getByText("yamada@example.com")).toBeVisible();
  await expect(page.getByText("takahashi@example.com")).toBeVisible();
});

test("an admin changes a user's organization from the user list", async ({ page }) => {
  page.on("dialog", (dialog) => dialog.accept());
  await page.goto("/admin/users?mock-role=admin");

  const row = page.getByRole("row").filter({ hasText: "sato@example.com" });
  const cell = row.getByRole("cell", { name: "開発部" });
  // As a person does it: the first click selects the cell, the double-click opens the options.
  await cell.click();
  await cell.dblclick();
  await page.getByRole("option", { name: "大阪支社" }).click();
  await expect(row.getByRole("cell", { name: "大阪支社" })).toBeVisible();
});

test("cancelling the confirmation keeps the user's organization", async ({ page }) => {
  page.on("dialog", (dialog) => dialog.dismiss());
  await page.goto("/admin/users?mock-role=admin");

  const row = page.getByRole("row").filter({ hasText: "sato@example.com" });
  const cell = row.getByRole("cell", { name: "開発部" });
  await cell.click();
  // The selected cell is named after its row, for screen readers.
  await expect(page.getByLabel("佐藤 花子さんの所属")).toHaveCount(1);
  await cell.dblclick();
  await page.getByRole("option", { name: "大阪支社" }).click();
  await expect(row.getByText("開発部")).toBeVisible();
  await expect(row.getByText("大阪支社")).toHaveCount(0);
});

test("signing in leads to the home page", async ({ page }) => {
  await page.goto("/sign-in?mock-role=anonymous");
  await page.getByLabel(/メールアドレス|email/i).fill("yamada@example.com");
  await page.getByLabel(/パスワード|password/i).fill("password1");
  await page.getByRole("button", { name: /サインイン|sign in/i }).click();

  await expect(page).toHaveURL("/");
  await expect(page.getByText("連携サービス")).toBeVisible();
});

test("a page that needs sign-in sends an anonymous visitor to sign-in", async ({ page }) => {
  await page.goto("/management-session?mock-role=anonymous");

  await expect(page).toHaveURL(/\/sign-in/);
});

test("the user icon opens and closes the account menu", async ({ page }) => {
  await page.goto("/?mock-role=user");
  await expect(page.getByText("連携サービス")).toBeVisible();
  const menu = page.getByText("ユーザ情報更新");
  await expect(menu).toBeHidden();

  await page.getByRole("button", { name: "アカウントメニュー" }).click();
  await expect(menu).toBeVisible();

  // a click elsewhere closes it
  await page.getByText("連携サービス").click();
  await expect(menu).toBeHidden();

  // the icon toggles it
  await page.getByRole("button", { name: "アカウントメニュー" }).click();
  await expect(menu).toBeVisible();
  await page.getByRole("button", { name: "アカウントメニュー" }).click();
  await expect(menu).toBeHidden();

  // choosing a page closes it
  await page.getByRole("button", { name: "アカウントメニュー" }).click();
  await page.getByRole("link", { name: "セッション管理" }).click();
  await expect(page).toHaveURL("/management-session");
  await expect(menu).toBeHidden();
});

test("a user opens their groups from the account menu and makes one", async ({ page }) => {
  await page.goto("/?mock-role=user");
  await page.getByRole("button", { name: "アカウントメニュー" }).click();
  await page.getByRole("link", { name: "グループ" }).click();
  await page.getByRole("link", { name: /営業部の共有/ }).click();
  await expect(page.getByRole("list", { name: "メンバー" })).toContainText("佐藤 花子（sato@example.com）");

  await page.getByRole("button", { name: "グループを作る" }).click();
  const form = page.getByRole("form", { name: "グループの作成" });
  await form.getByLabel("名前").fill("経理の共有");
  await form.getByRole("button", { name: "作成する" }).click();
  await expect(page.getByRole("heading", { name: "経理の共有" })).toBeVisible();
  await expect(page.getByRole("list", { name: "メンバー" })).toContainText("山田 太郎（yamada@example.com）");
});

test("a user finds a secret item across their groups and registers one beside its group", async ({ page }) => {
  await page.goto("/?mock-role=user");
  await page.getByRole("button", { name: "アカウントメニュー" }).click();
  await page.getByRole("link", { name: "秘密", exact: true }).click();
  await page
    .getByRole("list", { name: "秘密の項目一覧" })
    .getByRole("link", { name: /Slack のボットトークン/ })
    .click();
  await expect(page.getByRole("heading", { name: "Slack のボットトークン" })).toBeVisible();
  await expect(page.getByRole("region", { name: "属性" })).toContainText("teppen-sales");

  await page.getByRole("link", { name: "← 営業部の共有" }).click();
  await page.getByRole("link", { name: "登録する" }).click();
  const form = page.getByRole("form", { name: "秘密の項目の登録" });
  await form.getByLabel(/^名前/).fill("GitLab のトークン");
  await form.getByLabel("秘密の欄 1 の名前").fill("token");
  await form.getByLabel("秘密の欄 1 の値").fill("glpat-xxxx");
  await form.getByRole("button", { name: "登録する" }).click();
  await expect(page.getByRole("heading", { name: "GitLab のトークン" })).toBeVisible();
  await expect(page.getByText("glpat-xxxx")).toHaveCount(0);
});

test("a user opens their apps from the account menu and makes one with an API", async ({ page }) => {
  await page.goto("/?mock-role=user");
  await page.getByRole("button", { name: "アカウントメニュー" }).click();
  await page.getByRole("link", { name: "アプリ", exact: true }).click();
  await page.getByRole("link", { name: /社内 Wiki/ }).click();
  const menu = page.getByRole("navigation", { name: "アプリのメニュー" });
  await menu.getByRole("link", { name: /^公開する API/ }).click();
  await expect(page.getByRole("region", { name: "API", exact: true })).toContainText("https://auth.example.com/apis/api-a1b2c3d4");

  await page.getByRole("button", { name: "アプリを作る" }).click();
  const form = page.getByRole("form", { name: "アプリの作成" });
  await form.getByLabel("名前").fill("経費");
  await form.getByRole("button", { name: "作成する" }).click();
  await expect(page.getByRole("heading", { name: "経費" })).toBeVisible();
  await menu.getByRole("link", { name: /^公開する API/ }).click();
  const api = page.getByRole("region", { name: "API", exact: true });
  await api.getByRole("button", { name: "API を作る" }).click();
  const apiForm = page.getByRole("form", { name: "API の作成" });
  await apiForm.getByRole("button", { name: "スコープを足す" }).click();
  await apiForm.getByLabel("スコープ 1 の名前").fill("expenses:read");
  await apiForm.getByRole("button", { name: "作成する" }).click();
  await expect(api.getByRole("table", { name: "スコープ" })).toContainText("expenses:read");
});

test("an owner issues a client_secret on the SSO tab, and sees it once", async ({ page }) => {
  await page.goto("/apps/app-a1b2c3d4?mock-role=user");
  await page.getByRole("navigation", { name: "アプリのメニュー" }).getByRole("link", { name: "SSO", exact: true }).click();
  await expect(page.getByRole("region", { name: "SSO の設定" })).toContainText("https://wiki.example.com/oidc/callback");
  const secrets = page.getByRole("region", { name: "client_secret" });
  await secrets.getByRole("button", { name: "client_secret を発行する" }).click();
  const form = secrets.getByRole("form", { name: "client_secret の発行" });
  await form.getByLabel(/^名前/).fill("検証");
  await form.getByRole("button", { name: "発行する" }).click();
  await expect(secrets.getByRole("status", { name: "発行した client_secret" })).toContainText("auth_cs_");
  await secrets.getByRole("button", { name: "閉じる" }).click();
  await expect(secrets.getByText(/auth_cs_/)).toHaveCount(0);
});

test("an owner asks to use the auth app's API and approves a request for their own", async ({ page }) => {
  await page.goto("/apps/app-a1b2c3d4/grants?mock-role=user");
  const using = page.getByRole("region", { name: "使う API" });
  await using.getByRole("button", { name: "スコープを申し込む" }).click();
  const dialog = page.getByRole("dialog", { name: "スコープを申し込む" });
  await dialog.getByLabel("申し込む API").selectOption({ label: "認証アプリ（認証アプリ自身）" });
  await dialog.getByLabel("申し込むスコープ").selectOption("users:read");
  await dialog.getByRole("button", { name: "申し込む" }).click();
  await expect(using.getByRole("row", { name: /users:read/ })).toContainText("申し込み中");

  await page
    .getByRole("navigation", { name: "アプリのメニュー" })
    .getByRole("link", { name: /^公開する API/ })
    .click();
  const requests = page.getByRole("region", { name: "ほかのアプリからの申し込み" });
  await requests.getByRole("button", { name: "監視 の pages:read（人の代わり）を許す" }).click();
  await expect(requests.getByRole("row", { name: /監視/ })).toContainText("許可");
});

test("an admin approves a request for the auth app's own API", async ({ page }) => {
  await page.goto("/admin/apps?mock-role=admin");
  const requests = page.getByRole("region", { name: "認証アプリ自身の API の申し込み" });
  await requests.getByRole("button", { name: "社内 Wiki の organizations:read（システムユーザー）を許す" }).click();
  await expect(requests.getByRole("row", { name: /社内 Wiki.*organizations:read/ })).toContainText("許可");
});

test("an owner requests the approval of a new key on the app's screen", async ({ page }) => {
  await page.goto("/apps/app-mockExp01?mock-role=user");
  const section = page.getByRole("region", { name: "承認", exact: true });
  await section.getByRole("button", { name: "鍵を入れ替える" }).click();
  const dialog = page.getByRole("dialog", { name: "承認を申し込む" });
  await expect(dialog).toContainText("https://expenses.example.com/auth-setup/jwks.json");
  await dialog.getByRole("button", { name: "申し込む" }).click();
  await expect(section).toContainText("承認待ち");
});

test("an admin approves an app an owner requested the approval of", async ({ page }) => {
  page.on("dialog", (dialog) => dialog.accept());
  await page.goto("/admin/apps?mock-role=admin");
  const requests = page.getByRole("region", { name: "アプリの承認" });
  const request = requests.getByRole("region", { name: "社内 Wiki の申し込み" });
  await expect(request).toContainText("https://gitlab.example.com/tools/wiki");
  await request.getByRole("button", { name: "承認する" }).click();
  await expect(requests.getByRole("status")).toHaveText("アプリ「社内 Wiki」を承認しました。");
  await expect(request).toBeHidden();
});

test("an owner makes a system user of their approved app and adds a manager", async ({ page }) => {
  await page.goto("/apps/app-mockExp01/system-users?mock-role=user");
  const section = page.getByRole("region", { name: "システムユーザー" });
  await expect(section.getByRole("link", { name: "report-job" })).toBeVisible();

  await section.getByRole("button", { name: "システムユーザーを作る" }).click();
  const dialog = page.getByRole("dialog", { name: "システムユーザーを作る" });
  await dialog.getByLabel("名前").fill("nightly");
  await dialog.getByRole("button", { name: "作る" }).click();
  await expect(page.getByRole("heading", { name: "nightly" })).toBeVisible();
  const managers = page.getByRole("list", { name: "nightly の管理者" });
  await expect(managers).toContainText("山田 太郎（yamada@example.com）作った人");

  await page.getByLabel("nightly の管理者に足すユーザー").selectOption({ label: "佐藤 花子（sato@example.com）" });
  await page.getByRole("button", { name: "足す" }).click();
  await expect(managers).toContainText("佐藤 花子（sato@example.com）");
});

test("a manager gives a system user a scope the app may use", async ({ page }) => {
  await page.goto("/apps/app-mockExp01/system-users/sysuser-1m0TLAji?mock-role=user");
  await page.getByRole("button", { name: "スコープを選ぶ" }).click();
  const form = page.getByRole("form", { name: "report-job のスコープを選ぶ" });
  await form
    .getByRole("group", { name: "社内 Wiki" })
    .getByRole("checkbox", { name: /^pages:read/ })
    .check();
  await form.getByRole("button", { name: "保存する" }).click();
  await expect(
    page.getByRole("table", { name: "report-job のスコープ" }).getByRole("row", { name: "社内 Wiki pages:read 使える" }),
  ).toBeVisible();
});

test("a group's manager adds a member and makes them a manager", async ({ page }) => {
  await page.goto("/groups/group-mockSales01?mock-role=user");
  await page.getByLabel("メンバーに足すユーザー").selectOption("4");
  await page.getByRole("button", { name: "メンバーに足す" }).click();
  const suzuki = page.getByRole("list", { name: "メンバー" }).getByRole("listitem").filter({ hasText: "鈴木 一郎" });
  await suzuki.getByRole("button", { name: "管理者にする" }).click();
  await expect(suzuki.getByText("管理者", { exact: true })).toBeVisible();
});
