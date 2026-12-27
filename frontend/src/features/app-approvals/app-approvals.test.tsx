import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { renderApp } from "@/test/render";

const region = (name: string) => screen.findByRole("region", { name });
type App = { approval: { key_thumbprint: string } | null };
const appOf = (api: { handle: (m: string, u: string) => { body?: unknown } }, id: string) =>
  api.handle("GET", `/api/v3/apps/${id}`).body as App;

// An app starts with its key, an owner requests the approval with the source code's URL, and an
// admin decides (ADR-026 §8).
describe("app approvals", () => {
  let confirm: ReturnType<typeof vi.spyOn>;
  beforeEach(() => {
    confirm = vi.spyOn(window, "confirm").mockReturnValue(true);
  });
  afterEach(() => vi.restoreAllMocks());

  it("lets an owner request the approval from the link the app opens, and an admin find it", async () => {
    const user = userEvent.setup();
    const { api } = renderApp("/app-registrations?user_code=BCDF-GHJK", "user");

    const section = await region("社内 Wiki の承認");
    expect(within(section).getByText("192.0.2.10")).toBeTruthy();
    expect(within(section).getByText("0ZcOCORZNYy-DWpqq30jZyJGHTN0d2HglBV3uiguA4I")).toBeTruthy();
    expect(within(section).getByText(/2 分前/)).toBeTruthy();
    expect(within(section).getByRole("note").textContent).toContain("覚えがなければ、申し込まないでください");
    expect(within(section).getByRole<HTMLButtonElement>("button", { name: "申し込む" }).disabled).toBe(true);

    const url = within(section).getByLabelText(/リポジトリの URL/);
    await user.type(url, "git@gitlab.example.com:tools/wiki");
    await user.click(within(section).getByRole("button", { name: "申し込む" }));
    expect((await within(section).findByRole("alert")).textContent).toContain("https:// か http:// で始まる URL");

    await user.clear(url);
    await user.type(url, "https://gitlab.example.com/tools/wiki-next");
    await user.click(within(section).getByRole("button", { name: "申し込む" }));
    expect(await within(section).findByText("承認待ち")).toBeTruthy();
    expect(within(section).queryByRole("form")).toBeNull();

    // It took the place of the app's request that was waiting.
    api.role = "admin";
    const listed = api.handle("GET", "/api/v3/app-registrations").body as { items: { user_code: string }[] };
    expect(listed.items.map((r) => r.user_code)).toEqual(["BCDF-GHJK", "LMNP-QRST"]);
  });

  it("fills in the repository of the last approval, and warns that the key is replaced", async () => {
    const { api } = renderApp("/app-registrations?user_code=BCDF-GHJK", "user");
    api.role = "admin";
    api.handle("POST", "/api/v3/app-registrations/GHJK-LMNP/approve");
    api.role = "user";

    const section = await region("社内 Wiki の承認");
    expect((within(section).getByLabelText(/リポジトリの URL/) as HTMLInputElement).value).toBe("https://gitlab.example.com/tools/wiki");
    expect(within(section).getByText(/鍵がこの申し込みの鍵に入れ替わり/)).toBeTruthy();
  });

  it("does not let an administrator who is no owner request it", async () => {
    renderApp("/app-registrations?user_code=BCDF-GHJK", "admin");

    const section = await region("社内 Wiki の承認");
    expect(within(section).getByText(/申し込めるのは、アプリの持ち主だけです/)).toBeTruthy();
    expect(within(section).queryByRole("form")).toBeNull();
  });

  it("asks for the code without the link, and says why one does not open", async () => {
    const user = userEvent.setup();
    renderApp("/app-registrations", "user");

    const open = async (code: string) => {
      const input = await screen.findByLabelText("アプリに出ている確認コード");
      await user.clear(input);
      await user.type(input, code);
      await user.click(screen.getByRole("button", { name: "開く" }));
    };
    await open("BBBB-BBBB");
    expect((await screen.findByRole("alert")).textContent).toContain("その確認コードの申し込みはありません。");
    await open("vwxzbcdf");
    expect(within(await region("社内 Wiki の承認")).getByText("期限切れ")).toBeTruthy();
  });

  it("brings a signed-out owner back to the link once they signed in", async () => {
    const user = userEvent.setup();
    const { api, router } = renderApp("/app-registrations?user_code=BCDF-GHJK", "anonymous");

    await user.type(await screen.findByLabelText(/メールアドレス|email/i), "yamada@example.com");
    await user.type(screen.getByLabelText(/パスワード|password/i), "password1");
    api.role = "user";
    await user.click(screen.getByRole("button", { name: /サインイン|sign in/i }));

    expect(await region("社内 Wiki の承認")).toBeTruthy();
    expect(router.state.location.search).toBe("?user_code=BCDF-GHJK");
  });

  it("shows an admin what was requested, and approves it", async () => {
    const user = userEvent.setup();
    const { api } = renderApp("/admin/apps", "admin");

    const section = await region("アプリの承認");
    const request = await within(section).findByRole("region", { name: "社内 Wiki の申し込み" });
    expect(within(section).getByText("2")).toBeTruthy(); // waiting
    expect(within(request).getAllByText(/佐藤 花子（sato@example.com）/).length).toBeGreaterThan(0);
    expect(within(request).getByRole("link", { name: "https://gitlab.example.com/tools/wiki" })).toBeTruthy();
    expect(within(request).getByText("192.0.2.11")).toBeTruthy();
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
    expect(within(approval).getByRole("link", { name: "https://gitlab.example.com/infra/monitoring" })).toBeTruthy();
    await user.click(within(approval).getByRole("button", { name: "承認を外す" }));

    expect(confirm).toHaveBeenCalledWith(expect.stringContaining("アプリ「監視」の承認を外しますか。鍵も消え"));
    expect(await within(approval).findByText("未承認")).toBeTruthy();
    expect(appOf(api, "app-mockMon01").approval).toBeNull();
  });

  it("shows an owner how the app asks", async () => {
    renderApp("/apps/app-a1b2c3d4", "user");

    const approval = await region("承認");
    expect(within(approval).getByText("未承認")).toBeTruthy();
    expect(within(approval).getByText("POST /oauth2/device_authorization")).toBeTruthy();
  });

  it("shows an owner the approval without the button to withdraw it", async () => {
    const { api } = renderApp("/apps/app-a1b2c3d4", "user");
    // Approved before the screen loads the app.
    api.role = "admin";
    api.handle("POST", "/api/v3/app-registrations/GHJK-LMNP/approve");
    api.role = "user";

    const approval = await region("承認");
    expect(await within(approval).findByText("承認済み")).toBeTruthy();
    expect(within(approval).queryByRole("button")).toBeNull();
  });
});
