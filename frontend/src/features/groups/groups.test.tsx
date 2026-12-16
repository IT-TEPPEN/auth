import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import { renderApp } from "@/test/render";

const list = () => screen.findByRole("list", { name: "グループ一覧" });
const form = () => screen.getByRole("form", { name: "グループの作成" });

// The groups screen (ADR-022), behind SECRETS_ENABLED.
describe("groups screen", () => {
  it("lists only the groups the user is in, with the user's place in each", async () => {
    renderApp("/groups", "user");

    const item = within(await list()).getByRole("link", { name: /営業部の共有/ });
    expect(within(item).getByText("管理者")).toBeTruthy();
    expect(within(item).getByText("メンバー 2 人")).toBeTruthy();
    expect(screen.queryByText("基盤チーム")).toBeNull();
  });

  it("lists every group to an admin, without a place in those they are not in", async () => {
    renderApp("/groups", "admin");

    const item = within(await list()).getByRole("link", { name: /基盤チーム/ });
    expect(within(item).queryByText("管理者")).toBeNull();
    expect(within(item).queryByText("メンバー")).toBeNull();
  });

  it("opens a group beside the list, with its members, managers and system users", async () => {
    const user = userEvent.setup();
    renderApp("/groups", "user");

    await user.click(within(await list()).getByRole("link", { name: /営業部の共有/ }));

    const members = await screen.findByRole("list", { name: "メンバー" });
    const yamada = within(members).getByText("山田 太郎（yamada@example.com）").closest("li")!;
    expect(within(yamada).getByText("管理者")).toBeTruthy();
    const sato = within(members).getByText("佐藤 花子（sato@example.com）").closest("li")!;
    expect(within(sato).queryByText("管理者")).toBeNull();
    expect(within(screen.getByRole("list", { name: "システムユーザー" })).getByText("sysuser-1m0TLAji")).toBeTruthy();
    expect(within(await list()).getByRole("link", { name: /営業部の共有/ }).getAttribute("aria-current")).toBe("page");
  });

  it("says why a group the user is not in is not shown", async () => {
    renderApp("/groups/group-mockInfra01", "user");

    expect((await screen.findByRole("alert")).textContent).toBe("[UGR002] このグループを見る権限がありません。");
  });

  it("creates a group with the creator as its manager and opens it", async () => {
    const { router } = renderApp("/groups", "user");
    const user = userEvent.setup();
    await list();

    await user.click(screen.getByRole("button", { name: "グループを作る" }));
    await user.click(within(form()).getByRole("button", { name: "作成する" }));
    expect(await within(form()).findByText("入力してください。")).toBeTruthy();

    await user.type(within(form()).getByLabelText(/^名前/), "経理の共有");
    await user.click(within(form()).getByRole("button", { name: "作成する" }));

    expect(await screen.findByRole("heading", { name: "経理の共有" })).toBeTruthy();
    expect(router.state.location.pathname).toMatch(/^\/groups\/group-/);
    expect(within(await list()).getByRole("link", { name: /経理の共有/ })).toBeTruthy();
  });

  it("goes back to the list when creating is cancelled", async () => {
    renderApp("/groups?action=create", "user");
    const user = userEvent.setup();

    await user.click(await screen.findByRole("button", { name: "やめる" }));
    expect(await screen.findByText(/左の一覧からグループを選ぶと/)).toBeTruthy();
  });

  it("offers groups in the account menu only where the server has them", async () => {
    renderApp("/", "user");
    expect(await screen.findByRole("link", { name: "グループ" })).toBeTruthy();
  });

  it("hides groups where the server is without them", async () => {
    renderApp("/groups", "user", { secretsEnabled: false });

    expect((await screen.findByRole("alert")).textContent).toBe("グループは、この環境ではまだ使えません。");
    expect(screen.queryByRole("button", { name: "グループを作る" })).toBeNull();
    await waitFor(() => expect(screen.getByRole("link", { name: "セッション管理" })).toBeTruthy());
    expect(screen.queryByRole("link", { name: "グループ" })).toBeNull();
  });
});
