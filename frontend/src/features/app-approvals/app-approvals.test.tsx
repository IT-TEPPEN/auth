import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { renderApp } from "@/test/render";

const region = (name: string) => screen.findByRole("region", { name });
type App = { approval: { key_thumbprint: string } | null };
const appOf = (api: { handle: (m: string, u: string) => { body?: unknown } }, id: string) =>
  api.handle("GET", `/api/v3/apps/${id}`).body as App;

// An app asks with its key, and an admin approves or rejects it by the code the app shows
// (ADR-026 §8).
describe("app approvals", () => {
  let confirm: ReturnType<typeof vi.spyOn>;
  beforeEach(() => {
    confirm = vi.spyOn(window, "confirm").mockReturnValue(true);
  });
  afterEach(() => vi.restoreAllMocks());

  it("opens the request of the code typed in any case, and approves it", async () => {
    const user = userEvent.setup();
    const { api } = renderApp("/admin/apps", "admin");

    const section = await region("アプリの承認");
    await user.type(within(section).getByLabelText("確認コード"), "bcdfghjk");
    await user.click(within(section).getByRole("button", { name: "確かめる" }));

    const request = await within(section).findByRole("region", { name: "申し込み BCDF-GHJK" });
    expect(within(request).getByText("承認待ち")).toBeTruthy();
    expect(within(request).getByRole("link", { name: "社内 Wiki" })).toBeTruthy();
    expect(within(request).getByText(/山田 太郎（yamada@example.com）\s+佐藤 花子（sato@example.com）/)).toBeTruthy();
    expect(within(request).getByText("192.0.2.10")).toBeTruthy();
    expect(within(request).getByText("0ZcOCORZNYy-DWpqq30jZyJGHTN0d2HglBV3uiguA4I")).toBeTruthy();
    expect(within(request).queryByRole("note")).toBeNull(); // not approved before

    await user.click(within(request).getByRole("button", { name: "承認する" }));

    expect(confirm).toHaveBeenCalledWith("アプリ「社内 Wiki」を承認しますか。");
    expect(await within(request).findByText("承認した")).toBeTruthy();
    expect(within(request).getByText(/決めた人/)).toBeTruthy();
    expect(within(request).queryByRole("button", { name: "承認する" })).toBeNull();
    expect(appOf(api, "app-a1b2c3d4").approval?.key_thumbprint).toBe("0ZcOCORZNYy-DWpqq30jZyJGHTN0d2HglBV3uiguA4I");
    const row = screen.getAllByRole("row").find((r) => within(r).queryByText("社内 Wiki"))!;
    await waitFor(() => expect(within(row).getByText("承認済み")).toBeTruthy());
  });

  it("fills the code in from the link the app shows, and warns that approving replaces the key", async () => {
    const user = userEvent.setup();
    const { api } = renderApp("/admin/apps?user_code=LMNP-QRST", "admin");

    const request = await screen.findByRole("region", { name: "申し込み LMNP-QRST" });
    expect(within(request).getByRole("note").textContent).toContain("鍵がこの申し込みの鍵に入れ替わり");
    expect(within(request).getByRole("note").textContent).toContain("NzbLsXh8uDCcd-6MNwXF4W_7noWXFZAfHkxZsRGC9Xs");

    confirm.mockReturnValue(false);
    await user.click(within(request).getByRole("button", { name: "承認する" }));
    expect(confirm).toHaveBeenCalledWith("アプリ「監視」を承認しますか。いまの鍵は使えなくなります。");
    expect(appOf(api, "app-mockMon01").approval?.key_thumbprint).toBe("NzbLsXh8uDCcd-6MNwXF4W_7noWXFZAfHkxZsRGC9Xs");

    confirm.mockReturnValue(true);
    await user.click(within(request).getByRole("button", { name: "断る" }));
    expect(confirm).toHaveBeenLastCalledWith("アプリ「監視」の申し込みを断りますか。");
    expect(await within(request).findByText("断った")).toBeTruthy();
    expect(appOf(api, "app-mockMon01").approval?.key_thumbprint).toBe("NzbLsXh8uDCcd-6MNwXF4W_7noWXFZAfHkxZsRGC9Xs");
  });

  it("says an expired request cannot be decided, and an unknown code is not found", async () => {
    const user = userEvent.setup();
    renderApp("/admin/apps?user_code=vwxz-bcdf", "admin");

    const request = await screen.findByRole("region", { name: "申し込み VWXZ-BCDF" });
    expect(within(request).getByText("期限切れ")).toBeTruthy();
    expect(within(request).queryByRole("button", { name: "承認する" })).toBeNull();

    const section = await region("アプリの承認");
    const code = within(section).getByLabelText("確認コード");
    await user.clear(code);
    await user.type(code, "BBBB-BBBB");
    await user.click(within(section).getByRole("button", { name: "確かめる" }));
    expect((await within(section).findByRole("alert")).textContent).toContain("その確認コードの申し込みはありません。");
    expect(within(section).queryByRole("region")).toBeNull();
  });

  it("shows the app's approval, and only an admin withdraws it", async () => {
    const user = userEvent.setup();
    const { api } = renderApp("/apps/app-mockMon01", "admin");

    const approval = await region("承認");
    expect(within(approval).getByText("承認済み")).toBeTruthy();
    expect(within(approval).getByText("NzbLsXh8uDCcd-6MNwXF4W_7noWXFZAfHkxZsRGC9Xs")).toBeTruthy();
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
    api.handle("POST", "/api/v3/app-registrations/BCDF-GHJK/approve");
    api.role = "user";

    const approval = await region("承認");
    expect(await within(approval).findByText("承認済み")).toBeTruthy();
    expect(within(approval).queryByRole("button")).toBeNull();
  });
});
