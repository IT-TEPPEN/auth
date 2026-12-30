import { act, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { renderApp } from "@/test/render";

const region = (name: string) => screen.findByRole("region", { name });
const requestIn = (container: HTMLElement) => within(container).findByRole("region", { name: "最後の申し込み" });

// An owner requests the approval with the source code's URL, and an admin decides (ADR-026 §8).
type App = { approval: { key_thumbprint: string } | null };
const appOf = (api: { handle: (m: string, u: string) => { body?: unknown } }, id: string) =>
  api.handle("GET", `/api/v3/apps/${id}`).body as App;

describe("app approvals", () => {
  let confirm: ReturnType<typeof vi.spyOn>;
  beforeEach(() => {
    confirm = vi.spyOn(window, "confirm").mockReturnValue(true);
  });
  afterEach(() => vi.restoreAllMocks());

  const openForm = async (user: ReturnType<typeof userEvent.setup>, button: string) => {
    await user.click(within(await region("承認")).getByRole("button", { name: button }));
    return screen.findByRole("dialog", { name: "承認を申し込む" });
  };

  it("lets an owner request the approval with the key under the app's URL", async () => {
    const user = userEvent.setup();
    const { api } = renderApp("/apps/app-mockExp01", "user");

    const dialog = await openForm(user, "鍵を入れ替える");
    expect(within(dialog).getByText("https://expenses.example.com/auth-setup/jwks.json")).toBeTruthy();
    expect(within(dialog).queryByLabelText(/公開鍵/)).toBeNull();
    expect(within(dialog).getByRole("note").textContent).toContain("q3Jm1hS0d6lYp1p3v0aTq0C1yEkRmvHn3cK5Pz8yQ2w");
    const url = within(dialog).getByLabelText<HTMLInputElement>(/リポジトリの URL/);
    expect(url.value).toBe("https://gitlab.example.com/finance/expenses");

    await user.clear(url);
    await user.type(url, "git@gitlab.example.com:finance/expenses");
    await user.click(within(dialog).getByRole("button", { name: "申し込む" }));
    expect(await within(dialog).findByText(/https:\/\/ か http:\/\/ で始まる URL/)).toBeTruthy();

    await user.clear(url);
    await user.type(url, "https://gitlab.example.com/finance/expenses-next");
    await user.click(within(dialog).getByRole("button", { name: "申し込む" }));
    const request = await requestIn(await region("承認"));
    expect(within(request).getByText("承認待ち")).toBeTruthy();
    expect(within(request).getByText("0ZcOCORZNYy-DWpqq30jZyJGHTN0d2HglBV3uiguA4I")).toBeTruthy();

    api.role = "admin";
    const listed = api.handle("GET", "/api/v3/approval-requests").body as { items: { id: string }[] };
    expect(listed.items.map((a) => a.id)).toContain("app-mockExp01");
  });

  it("says why the key could not be taken", async () => {
    const user = userEvent.setup();
    const { api } = renderApp("/apps/app-mockExp01", "user");
    api.handle("PATCH", "/api/v3/apps/app-mockExp01", { version: 1, url: "https://down.invalid" });

    const dialog = await openForm(user, "鍵を入れ替える");
    await user.click(within(dialog).getByRole("button", { name: "申し込む" }));
    expect((await within(dialog).findByRole("alert")).textContent).toContain("公開鍵を取れませんでした");
  });

  it("lets the owner of an app without a URL paste the public key", async () => {
    const user = userEvent.setup();
    const { api, router } = renderApp("/", "user");
    const made = api.handle("POST", "/api/v3/apps", { name: "集計" }).body as { id: string };
    await act(() => router.navigate(`/apps/${made.id}`));

    const dialog = await openForm(user, "承認を申し込む");
    const submit = within(dialog).getByRole<HTMLButtonElement>("button", { name: "申し込む" });
    await user.type(within(dialog).getByLabelText(/リポジトリの URL/), "https://gitlab.example.com/tools/batch");
    expect(submit.disabled).toBe(true);
    const key = within(dialog).getByLabelText(/公開鍵/);
    await user.click(key);
    await user.paste('{"kty":"OKP","crv":"Ed25519","x":"AA","d":"AA"}');
    await user.click(submit);
    expect(await within(dialog).findByText(/秘密の鍵は貼れません/)).toBeTruthy();

    await user.clear(key);
    await user.click(key);
    await user.paste('{"kty":"OKP","crv":"Ed25519","x":"AA"}');
    await user.click(submit);
    expect(within(await requestIn(await region("承認"))).getByText(/持ち主が貼った/)).toBeTruthy();
  });

  it("does not let an administrator who is no owner request it", async () => {
    renderApp("/apps/app-a1b2c3d4", "admin");

    const approval = await region("承認");
    expect(within(approval).getByText("申し込めるのは、アプリの持ち主だけです。")).toBeTruthy();
    expect(within(approval).queryByRole("button")).toBeNull();
  });

  it("shows an owner how the last request ended", async () => {
    const { api } = renderApp("/apps/app-a1b2c3d4", "user");
    // Before the screen loads the app.
    api.role = "admin";
    api.handle("POST", "/api/v3/apps/app-a1b2c3d4/approval-requests/apr-mockWiki/reject");
    api.role = "user";

    const approval = await region("承認");
    expect(within(await requestIn(approval)).getByText("断られた")).toBeTruthy();
    expect(within(approval).getByRole("button", { name: "申し込み直す" })).toBeTruthy();
  });

  it("warns an owner that changing the URL cancels the request, and cancels it", async () => {
    const user = userEvent.setup();
    renderApp("/apps/app-a1b2c3d4", "user");

    await requestIn(await region("承認"));
    await user.click(screen.getByRole("button", { name: /URL を変える/ }));
    const form = screen.getByRole("form", { name: "アプリの変更" });
    expect(within(form).queryByRole("note")).toBeNull();
    await user.type(within(form).getByLabelText(/アプリの URL/), "/next");
    expect(within(form).getByRole("note").textContent).toContain("申し込みは取り消されます");
    await user.click(within(form).getByRole("button", { name: "保存する" }));

    expect(await within(await region("承認")).findByRole("button", { name: "承認を申し込む" })).toBeTruthy();
    expect(screen.queryByRole("region", { name: "最後の申し込み" })).toBeNull();
  });

  it("brings a signed-out person back to the page once they signed in", async () => {
    const user = userEvent.setup();
    const { api, router } = renderApp("/apps/app-a1b2c3d4?from=mail", "anonymous");

    await user.type(await screen.findByLabelText(/メールアドレス|email/i), "yamada@example.com");
    await user.type(screen.getByLabelText(/パスワード|password/i), "password1");
    api.role = "user";
    await user.click(screen.getByRole("button", { name: /サインイン|sign in/i }));

    expect(await region("承認")).toBeTruthy();
    expect(router.state.location.search).toBe("?from=mail");
  });

  it("shows an admin what was requested, and approves it", async () => {
    const user = userEvent.setup();
    const { api } = renderApp("/admin/apps", "admin");

    const section = await region("アプリの承認");
    const request = await within(section).findByRole("region", { name: "社内 Wiki の申し込み" });
    expect(within(section).getByText("2")).toBeTruthy(); // waiting
    expect(within(request).getAllByText(/佐藤 花子（sato@example.com）/).length).toBeGreaterThan(0);
    expect(within(request).getByRole("link", { name: "https://gitlab.example.com/tools/wiki" })).toBeTruthy();
    expect(within(request).getByRole("link", { name: "https://wiki.example.com" })).toBeTruthy();
    expect(within(request).getByText("https://wiki.example.com/auth-setup/jwks.json")).toBeTruthy();
    expect(within(request).queryByRole("region", { name: "前の承認から変わったこと" })).toBeNull();
    expect(within(request).queryByRole("note")).toBeNull(); // not approved before

    await user.click(within(request).getByRole("button", { name: "承認する" }));

    expect(confirm).toHaveBeenCalledWith("アプリ「社内 Wiki」を承認しますか。");
    expect((await within(section).findByRole("status")).textContent).toBe("アプリ「社内 Wiki」を承認しました。");
    await waitFor(() => expect(within(section).queryByRole("region", { name: "社内 Wiki の申し込み" })).toBeNull());
    expect(appOf(api, "app-a1b2c3d4").approval?.key_thumbprint).toBe("Vb7sXq2nLrT0dKfWm4uYzHc9eJpAo5gRi1tMQvNk3Sw");
    const row = screen.getAllByRole("row").find((r) => within(r).queryByText("社内 Wiki"))!;
    await waitFor(() => expect(within(row).getByText("承認済み")).toBeTruthy());
  });

  it("warns an admin that approving replaces the key, and rejects", async () => {
    const user = userEvent.setup();
    const { api } = renderApp("/admin/apps", "admin");

    const section = await region("アプリの承認");
    const request = await within(section).findByRole("region", { name: "監視 の申し込み" });
    expect(within(request).queryByRole("button", { name: "承認する" })).toBeNull();
    await user.click(within(request).getByRole("button", { name: /監視/ }));
    expect(within(request).getByRole("note").textContent).toContain("NzbLsXh8uDCcd-6MNwXF4W_7noWXFZAfHkxZsRGC9Xs");

    expect(within(request).getByText(/持ち主が貼った/)).toBeTruthy();
    expect(within(request).getByRole("region", { name: "前の承認から変わったこと" }).textContent).toBe(
      "前の承認から変わったことアプリの URL：https://monitoring.example.com → なし",
    );

    confirm.mockReturnValue(false);
    await user.click(within(request).getByRole("button", { name: "承認する" }));
    expect(confirm).toHaveBeenCalledWith("アプリ「監視」を承認しますか。いまの鍵は使えなくなります。");

    confirm.mockReturnValue(true);
    await user.click(within(request).getByRole("button", { name: "断る" }));
    expect((await within(section).findByRole("status")).textContent).toBe("アプリ「監視」の申し込みを断りました。");
    expect(appOf(api, "app-mockMon01").approval?.key_thumbprint).toBe("NzbLsXh8uDCcd-6MNwXF4W_7noWXFZAfHkxZsRGC9Xs");
  });

  it("shows the app's approval, and only an admin withdraws it", async () => {
    const user = userEvent.setup();
    const { api } = renderApp("/apps/app-mockMon01", "admin");

    const approval = await region("承認");
    expect(within(approval).getByText("承認済み")).toBeTruthy();
    expect(within(approval).getByText("NzbLsXh8uDCcd-6MNwXF4W_7noWXFZAfHkxZsRGC9Xs")).toBeTruthy();
    expect(within(approval).getByText("https://monitoring.example.com/auth-setup/jwks.json")).toBeTruthy();
    await user.click(within(approval).getByRole("button", { name: "承認を外す" }));

    const dialog = await screen.findByRole("dialog", { name: "「監視」の承認を外しますか" });
    // It publishes no API, so no app calls it, and it has no scope for its system users.
    expect((await within(dialog).findByRole("region", { name: "使えなくなること" })).textContent).toContain("今の許可では、ありません。");
    expect(appOf(api, "app-mockMon01").approval).not.toBeNull();
    await user.click(within(dialog).getByRole("button", { name: "承認を外す" }));

    expect(await within(approval).findByText("未承認")).toBeTruthy();
    expect(appOf(api, "app-mockMon01").approval).toBeNull();
  });

  it("tells what stops with the approval, and what goes on", async () => {
    const user = userEvent.setup();
    const { api, router } = renderApp("/", "admin");
    api.handle("POST", "/api/v3/apis", { app_id: "app-mockExp01", name: "経費", scopes: [{ name: "items:read", grant_policy: "on_request" }] });
    const own = (api.handle("GET", "/api/v3/apis").body as { items: { id: string; app_id: string }[] }).items.find((a) => a.app_id === "app-mockExp01")!;
    api.handle("POST", "/api/v3/apps/app-mockExp01/grants", { api_id: "api-a1b2c3d4", scope: "pages:read", mode: "delegated" });
    api.handle("POST", "/api/v3/apps/app-a1b2c3d4/grants", { api_id: own.id, scope: "items:read", mode: "delegated" });
    api.handle("POST", "/api/v3/apps/app-mockExp01/sso", { client_type: "public", redirect_uris: ["https://expenses.example.com/callback"] });
    await act(() => router.navigate("/apps/app-mockExp01"));

    await user.click(within(await region("承認")).getByRole("button", { name: "承認を外す" }));
    const items = async (name: string) =>
      within(await screen.findByRole("region", { name }))
        .getAllByRole("listitem")
        .map((i) => i.textContent);
    expect(await items("使えなくなること")).toEqual([
      "ほかのアプリから呼ばれたときに、続けて「社内 Wiki」の API を呼ぶこと",
      "システムユーザーで、「認証アプリ」「社内 Wiki」の API を呼ぶこと",
    ]);
    expect(await items("今までどおり使えること")).toEqual([
      "サインインして使うこと（はじめての人などには、同意画面が出ます）",
      "「社内 Wiki」が、このアプリの API を呼ぶこと",
      "サインインした人の代わりに、「社内 Wiki」の API を呼ぶこと",
    ]);

    await user.click(screen.getByRole("button", { name: "やめる" }));
    expect(appOf(api, "app-mockExp01").approval).not.toBeNull();

    // Without it, the screen of the APIs tells what still waits for the approval.
    api.handle("DELETE", "/api/v3/apps/app-mockExp01/approval");
    await act(() => router.navigate("/"));
    await act(() => router.navigate("/apps/app-mockExp01/grants"));
    const note = within(await region("使う API"));
    await waitFor(() => expect(note.getByRole("note").textContent).toContain("続けてこれらの API を呼ぶこと"));
    expect(note.getByRole("note").textContent).toContain("システムユーザーで呼ぶこと");
  });

  it("shows an owner the approval without the button to withdraw it", async () => {
    const { api } = renderApp("/apps/app-a1b2c3d4", "user");
    // Approved before the screen loads the app.
    api.role = "admin";
    api.handle("POST", "/api/v3/apps/app-a1b2c3d4/approval-requests/apr-mockWiki/approve");
    api.role = "user";

    const approval = await region("承認");
    expect(await within(approval).findByText("承認済み")).toBeTruthy();
    expect(within(approval).queryByRole("button", { name: "承認を外す" })).toBeNull();
  });
});
