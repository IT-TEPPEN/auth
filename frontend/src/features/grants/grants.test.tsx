import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { renderApp } from "@/test/render";

const region = (name: string) => screen.findByRole("region", { name });
// The form to ask for a scope opens in a dialog on the app's 使う API tab.
const openRequest = async (user: ReturnType<typeof userEvent.setup>) => {
  await user.click(await screen.findByRole("button", { name: "スコープを申し込む" }));
  return screen.findByRole("dialog", { name: "スコープを申し込む" });
};
const tab = async (user: ReturnType<typeof userEvent.setup>, name: RegExp) =>
  user.click(within(await screen.findByRole("navigation", { name: "アプリのメニュー" })).getByRole("link", { name }));
const row = async (tableName: string, text: RegExp) => {
  const table = await screen.findByRole("table", { name: tableName });
  return within(table)
    .getAllByRole("row")
    .find((r) => text.test(r.textContent ?? ""))!;
};
type Grant = {
  app: { id: string };
  api_id: string;
  scope: string;
  mode: string;
  status: string;
};
// As the signed-in user sees them: path is /apps/{id} or /apis/{id}.
const grantsOf = (api: { handle: (m: string, u: string) => { body?: unknown } }, path: string) =>
  (api.handle("GET", `/api/v3${path}/grants`).body as { items: Grant[] }).items;

// Apps ask to use the scopes of other apps' APIs; the API's owners, and admins for the auth app's
// own API, decide (ADR-026 §3).
describe("grants", () => {
  beforeEach(() => vi.spyOn(window, "confirm").mockReturnValue(true));
  afterEach(() => vi.restoreAllMocks());

  it("asks for a scope in each mode checked, and not for the app's own API", async () => {
    const user = userEvent.setup();
    const { api } = renderApp("/apps/app-a1b2c3d4/grants", "user");

    const using = await openRequest(user);
    const apis = within(using).getByLabelText("申し込む API");
    expect(within(apis).queryByRole("option", { name: "社内 Wiki" })).toBeNull();
    expect(within(using).getByRole("button", { name: "申し込む" })).toHaveProperty("disabled", true);
    await user.selectOptions(apis, "認証アプリ（認証アプリ自身）");
    await user.selectOptions(within(using).getByLabelText("申し込むスコープ"), "users:read");
    await user.click(within(using).getByRole("checkbox", { name: "人の代わり" }));
    expect(within(using).getByRole("button", { name: "申し込む" })).toHaveProperty("disabled", true);
    await user.click(within(using).getByRole("checkbox", { name: "人の代わり" }));
    await user.click(within(using).getByRole("checkbox", { name: "システムユーザー" }));
    await user.click(within(using).getByRole("button", { name: "申し込む" }));

    await waitFor(async () => expect((await row("使う API", /users:read.*システムユーザー/)).textContent).toContain("申し込み中"));
    expect((await row("使う API", /users:read.*人の代わり/)).textContent).toContain("申し込み中");
    expect(screen.queryByRole("dialog", { name: "スコープを申し込む" })).toBeNull();
    expect(
      grantsOf(api, "/apps/app-a1b2c3d4")
        .filter((g) => g.scope === "users:read")
        .map((g) => g.mode),
    ).toEqual(["delegated", "system_user"]);
  });

  it("gets an on_request scope as it asks, and says so before", async () => {
    const user = userEvent.setup();
    const { api } = renderApp("/apps/app-a1b2c3d4/grants", "user");

    const using = await openRequest(user);
    await user.selectOptions(within(using).getByLabelText("申し込む API"), "認証アプリ（認証アプリ自身）");
    const scopes = within(using).getByLabelText("申し込むスコープ");
    expect(
      within(scopes).getByRole("option", { name: "own-organization:read：自分の所属組織と、そのメンバーを読む（申し込むと許す）" }),
    ).toBeTruthy();
    expect(within(scopes).getByRole("option", { name: "users:read：ユーザーの一覧と詳細を読む（管理者が許す）" })).toBeTruthy();
    await user.selectOptions(scopes, "own-organization:read");
    await user.click(within(using).getByRole("button", { name: "申し込む" }));

    await waitFor(async () => expect((await row("使う API", /own-organization:read/)).textContent).toContain("許可（申し込むと許す）"));
    const made = grantsOf(api, "/apps/app-a1b2c3d4").find((g) => g.scope === "own-organization:read") as Grant & {
      decided_by: number | null;
    };
    expect(made.status).toBe("approved");
    expect(made.decided_by).toBeNull();
  });

  it("names the owners as the approvers of another app's API, by the grant policy its owners chose", async () => {
    const user = userEvent.setup();
    const { api } = renderApp("/apps/app-mockMon01/grants", "admin");

    const using = await openRequest(user);
    await user.selectOptions(within(using).getByLabelText("申し込む API"), "社内 Wiki");
    const scopes = within(using).getByLabelText("申し込むスコープ");
    expect(within(scopes).getByRole("option", { name: "pages:write：ページを書く（持ち主が許す）" })).toBeTruthy();
    expect(within(scopes).getByRole("option", { name: "pages:read：ページを読む（申し込むと許す）" })).toBeTruthy();
    await user.selectOptions(scopes, "pages:write");
    await user.click(within(using).getByRole("button", { name: "申し込む" }));
    await waitFor(async () => expect((await row("使う API", /pages:write/)).textContent).toContain("申し込み中"));
    expect(grantsOf(api, "/apps/app-mockMon01").find((g) => g.scope === "pages:write")?.status).toBe("requested");
  });

  it("tells a grant approved on request from one somebody approved", async () => {
    renderApp("/apps/app-mockMon01/grants", "admin");

    expect((await row("使う API", /sites:read/)).textContent).toContain("許可（申し込むと許す）");
    const decided = (await row("使う API", /users:read/)).textContent;
    expect(decided).toContain("許可");
    expect(decided).not.toContain("申し込むと許す");
  });

  it("forgets the scope chosen when another API is chosen", async () => {
    const user = userEvent.setup();
    renderApp("/apps/app-mockMon01/grants", "admin");

    const using = await openRequest(user);
    await user.selectOptions(within(using).getByLabelText("申し込む API"), "認証アプリ（認証アプリ自身）");
    await user.selectOptions(within(using).getByLabelText("申し込むスコープ"), "users:read");
    await user.selectOptions(within(using).getByLabelText("申し込む API"), "社内 Wiki");
    expect(within(using).getByRole("button", { name: "申し込む" })).toHaveProperty("disabled", true);
  });

  it("asks again for a rejected scope and revokes a request", async () => {
    const user = userEvent.setup();
    const { api } = renderApp("/apps/app-a1b2c3d4/grants", "user");

    await user.click(
      within(await row("使う API", /users:read/)).getByRole("button", {
        name: "users:read（人の代わり）を申し込み直す",
      }),
    );
    await waitFor(async () => expect((await row("使う API", /users:read/)).textContent).toContain("申し込み中"));
    expect(
      within(await row("使う API", /users:read/)).queryByRole("button", {
        name: /申し込み直す/,
      }),
    ).toBeNull();

    await user.click(
      within(await row("使う API", /organizations:read/)).getByRole("button", {
        name: /取り消す/,
      }),
    );
    await waitFor(async () =>
      expect(within(await screen.findByRole("table", { name: "使う API" })).queryByText("organizations:read")).toBeNull(),
    );
    expect(window.confirm).toHaveBeenCalledWith(
      "認証アプリ（認証アプリ自身） の organizations:read（システムユーザー）の申し込みを取り消しますか。",
    );
    expect(grantsOf(api, "/apps/app-a1b2c3d4").map((g) => g.scope)).toEqual(["users:read"]);
  });

  it("says a grant, not a request, is revoked once approved", async () => {
    const user = userEvent.setup();
    renderApp("/apps/app-mockMon01/grants", "admin");

    await user.click(within(await row("使う API", /users:read/)).getByRole("button", { name: /取り消す/ }));
    expect(window.confirm).toHaveBeenCalledWith("認証アプリ（認証アプリ自身） の users:read（人の代わり）の許可を取り消しますか。");
  });

  it("lets the API's owners revoke a request, after asking", async () => {
    const user = userEvent.setup();
    renderApp("/apps/app-a1b2c3d4/api", "user");
    vi.mocked(window.confirm).mockReturnValueOnce(false);

    const requests = await region("ほかのアプリからの申し込み");
    await user.click(within(requests).getByRole("button", { name: "監視 の pages:read（人の代わり）を取り消す" }));
    expect(window.confirm).toHaveBeenCalledWith("アプリ「監視」の pages:read（人の代わり）を取り消しますか。");
    expect(within(requests).getByRole("row", { name: /監視/ })).toBeTruthy();

    await user.click(within(requests).getByRole("button", { name: "監視 の pages:read（人の代わり）を取り消す" }));
    await waitFor(() => expect(within(requests).queryByRole("row", { name: /監視/ })).toBeNull());
  });

  it("lets the API's owners approve and reject the requests for it", async () => {
    const user = userEvent.setup();
    const { api } = renderApp("/apps/app-a1b2c3d4/api", "user");

    const requests = await region("ほかのアプリからの申し込み");
    const request = within(requests).getByRole("row", { name: /監視/ });
    expect(
      within(request).getByText("鈴木 一郎（suzuki@example.com）", {
        exact: false,
      }),
    ).toBeTruthy();
    await user.click(
      within(request).getByRole("button", {
        name: "監視 の pages:read（人の代わり）を許す",
      }),
    );

    await waitFor(() => expect(within(requests).getByRole("row", { name: /監視/ }).textContent).toContain("許可"));
    const approved = within(requests).getByRole("row", { name: /監視/ });
    expect(within(approved).queryByRole("button", { name: /許す|断る/ })).toBeNull();
    expect(grantsOf(api, "/apis/api-a1b2c3d4").find((g) => g.app.id === "app-mockMon01")?.status).toBe("approved");
  });

  it("rejects a request, which can then still be approved", async () => {
    const user = userEvent.setup();
    renderApp("/apps/app-a1b2c3d4/api", "user");

    const requests = await region("ほかのアプリからの申し込み");
    await user.click(within(requests).getByRole("button", { name: /を断る$/ }));
    await waitFor(() => expect(within(requests).getByRole("row", { name: /監視/ }).textContent).toContain("断られた"));
    expect(within(requests).queryByRole("button", { name: /を断る$/ })).toBeNull();
    expect(within(requests).getByRole("button", { name: /を許す$/ })).toBeTruthy();
  });

  it("shows why a scope in use is not removed from the API", async () => {
    const user = userEvent.setup();
    renderApp("/apps/app-a1b2c3d4/api", "user");

    await user.click(
      await within(await region("API")).findByRole("button", {
        name: "API を変える",
      }),
    );
    const form = screen.getByRole("form", { name: "API の変更" });
    await user.click(within(form).getByRole("button", { name: "スコープ 1 を消す" }));
    await user.click(within(form).getByRole("button", { name: "保存する" }));

    expect((await within(form).findByRole("alert")).textContent).toBe(
      "[UAP009] 許可か申し込みのあるスコープは消せません。先に取り消してください。",
    );
  });

  it("lets admins decide on the auth app's own API from the admin screen", async () => {
    const user = userEvent.setup();
    renderApp("/admin/apps", "admin");

    const requests = await region("認証アプリ自身の API の申し込み");
    await user.click(
      await within(requests).findByRole("button", {
        name: "社内 Wiki の organizations:read（システムユーザー）を許す",
      }),
    );
    await waitFor(() => expect(within(requests).getByRole("row", { name: /社内 Wiki.*organizations:read/ }).textContent).toContain("許可"));
  });

  it("lists the requests API by API, the secrets service's among them", async () => {
    renderApp("/admin/apps", "admin");

    const requests = await region("認証アプリ自身の API の申し込み");
    expect(await within(requests).findByRole("region", { name: "認証アプリの申し込み" })).toBeTruthy();
    const secrets = within(requests).getByRole("region", { name: "秘密の保管の申し込み" });
    expect(await within(secrets).findByText("申し込みはまだありません。")).toBeTruthy();
  });

  it("shows a refusal of a decision", async () => {
    const user = userEvent.setup();
    const { api } = renderApp("/admin/apps", "admin");

    const requests = await region("認証アプリ自身の API の申し込み");
    const button = await within(requests).findByRole("button", {
      name: "社内 Wiki の organizations:read（システムユーザー）を断る",
    });
    api.handle("POST", "/api/v3/grants/grant-mockG003/approve");
    await user.click(button);
    expect((await within(requests).findByRole("alert")).textContent).toBe("[UAG008] 許した申し込みは断れません。取り消してください。");
    expect(within(requests).getByRole("row", { name: /社内 Wiki.*organizations:read/ }).textContent).toContain("許可");
  });

  it("gets a scope as an approved app asks for it, which stops while the app's approval is withdrawn", async () => {
    const user = userEvent.setup();
    const { api } = renderApp("/apps/app-mockMon01/grants", "admin");
    // The owners of 社内 Wiki let approved apps have pages:comment on request.
    api.handle("PATCH", "/api/v3/apis/api-a1b2c3d4", {
      version: 1,
      scopes: [
        { name: "pages:read", description: "ページを読む", grant_policy: "on_request" },
        { name: "pages:write", description: "ページを書く" },
        { name: "pages:comment", description: "コメントを書く", grant_policy: "on_request_by_approved_app" },
      ],
    });

    const using = await openRequest(user);
    await user.selectOptions(within(using).getByLabelText("申し込む API"), "社内 Wiki");
    const scopes = within(using).getByLabelText("申し込むスコープ");
    expect(within(scopes).getByRole("option", { name: "pages:comment：コメントを書く（承認したアプリには申し込むと許す）" })).toBeTruthy();
    await user.selectOptions(scopes, "pages:comment");
    await user.click(within(using).getByRole("button", { name: "申し込む" }));
    await waitFor(async () => expect((await row("使う API", /pages:comment/)).textContent).toContain("許可（承認したアプリ）"));

    await tab(user, /^概要/);
    await user.click(within(await region("承認")).getByRole("button", { name: "承認を外す" }));
    const dialog = await screen.findByRole("dialog", { name: "「監視」の承認を外しますか" });
    expect((await within(dialog).findByRole("region", { name: "使えなくなること" })).textContent).toContain("「社内 Wiki」の pages:comment を使うこと");
    await user.click(within(dialog).getByRole("button", { name: "承認を外す" }));
    await tab(user, /^使う API/);
    await waitFor(async () => expect((await row("使う API", /pages:comment/)).textContent).toContain("止まっている（アプリの承認がない）"));
  });

  it("lets the API's owners approve a grant of an approved app, so that it works without the app's approval", async () => {
    const user = userEvent.setup();
    const { api } = renderApp("/apps/app-a1b2c3d4/api", "user");
    api.handle("PATCH", "/api/v3/apis/api-a1b2c3d4", {
      version: 1,
      scopes: [
        { name: "pages:read", description: "ページを読む", grant_policy: "on_request" },
        { name: "pages:write", description: "ページを書く" },
        { name: "pages:comment", description: "コメントを書く", grant_policy: "on_request_by_approved_app" },
      ],
    });
    api.role = "admin";
    api.handle("POST", "/api/v3/apps/app-mockMon01/grants", { api_id: "api-a1b2c3d4", scope: "pages:comment", mode: "delegated" });
    api.handle("DELETE", "/api/v3/apps/app-mockMon01/approval");
    api.role = "user";

    const stopped = await row("申し込み", /pages:comment/);
    expect(stopped.textContent).toContain("止まっている（アプリの承認がない）");
    await user.click(within(stopped).getByRole("button", { name: "監視 の pages:comment（人の代わり）を許す" }));

    await waitFor(async () => {
      const approved = (await row("申し込み", /pages:comment/)).textContent;
      expect(approved).toContain("許可");
      expect(approved).not.toContain("止まっている");
    });
    expect(grantsOf(api, "/apis/api-a1b2c3d4").find((g) => g.scope === "pages:comment")).toMatchObject({
      approved_by_policy: null,
      in_effect: true,
    });
  });
});
