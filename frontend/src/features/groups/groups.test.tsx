import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import { renderApp } from "@/test/render";

const dialog = () => screen.getByRole("dialog", { name: "グループを作る" });

// The groups screens (ADR-022), behind SECRETS_ENABLED.
describe("groups screens", () => {
  it("lists only the groups the user is in, with their managers", async () => {
    renderApp("/groups", "user");

    const row = (await screen.findByRole("link", { name: "営業部の共有" })).closest("tr")!;
    expect(within(row).getByText("山田 太郎（yamada@example.com）")).toBeTruthy();
    expect(screen.queryByText("基盤チーム")).toBeNull();
  });

  it("lists every group to an admin", async () => {
    renderApp("/groups", "admin");

    expect(await screen.findByRole("link", { name: "営業部の共有" })).toBeTruthy();
    expect(screen.getByRole("link", { name: "基盤チーム" })).toBeTruthy();
  });

  it("shows a group's members, its managers and its system users", async () => {
    renderApp("/groups/group-mockSales01", "user");

    const members = await screen.findByRole("list", { name: "メンバー" });
    expect(within(members).getByText("山田 太郎（yamada@example.com）・管理者")).toBeTruthy();
    expect(within(members).getByText("佐藤 花子（sato@example.com）")).toBeTruthy();
    expect(within(screen.getByRole("list", { name: "システムユーザー" })).getByText("sysuser-1m0TLAji")).toBeTruthy();
  });

  it("says why a group the user is not in is not shown", async () => {
    renderApp("/groups/group-mockInfra01", "user");

    expect((await screen.findByRole("alert")).textContent).toBe("[UGR002] このグループを見る権限がありません。");
  });

  it("creates a group with the creator as its manager and opens it", async () => {
    const { router } = renderApp("/groups", "user");
    const user = userEvent.setup();
    await screen.findByRole("link", { name: "営業部の共有" });

    await user.click(screen.getByRole("button", { name: "グループを作る" }));
    await user.click(within(dialog()).getByRole("button", { name: "作る" }));
    expect(await within(dialog()).findByText("入力してください。")).toBeTruthy();

    await user.type(within(dialog()).getByLabelText("名前"), "経理の共有");
    await user.click(within(dialog()).getByRole("button", { name: "作る" }));

    expect(await screen.findByRole("heading", { name: "経理の共有" })).toBeTruthy();
    expect(router.state.location.pathname).toMatch(/^\/groups\/group-/);
    expect(within(screen.getByRole("list", { name: "メンバー" })).getByText("山田 太郎（yamada@example.com）・管理者")).toBeTruthy();
  });

  it("offers groups in the account menu only where the server has them", async () => {
    renderApp("/", "user");
    expect(await screen.findByRole("link", { name: "グループ" })).toBeTruthy();
  });

  it("hides groups where the server is without them", async () => {
    renderApp("/groups", "user", { secretsEnabled: false });

    expect((await screen.findByRole("alert")).textContent).toBe("グループは、この環境ではまだ使えません。");
    await waitFor(() => expect(screen.getByRole("link", { name: "セッション管理" })).toBeTruthy());
    expect(screen.queryByRole("link", { name: "グループ" })).toBeNull();
  });
});
