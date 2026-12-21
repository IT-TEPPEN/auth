import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { renderApp } from "@/test/render";

const members = () => screen.findByRole("list", { name: "メンバー" });
const memberRow = async (name: string) =>
  within(await members())
    .getByText(new RegExp(name))
    .closest("li")!;
const section = (name: string) => screen.getByRole("region", { name });

// Putting people and system users in a group and taking them out (ADR-022). The API decides; these
// check that the screen offers what it allows and shows what it refuses.
describe("group membership", () => {
  beforeEach(() => vi.spyOn(window, "confirm").mockReturnValue(true));
  afterEach(() => vi.restoreAllMocks());

  it("lets a manager add a member, make them a manager and take them out again", async () => {
    const user = userEvent.setup();
    const { api } = renderApp("/groups/group-mockSales01", "user");
    await members();

    await user.selectOptions(screen.getByLabelText("メンバーに足すユーザー"), "4");
    await user.click(screen.getByRole("button", { name: "メンバーに足す" }));
    const suzuki = await memberRow("鈴木 一郎");

    await user.click(within(suzuki).getByRole("button", { name: "管理者にする" }));
    expect(await within(await memberRow("鈴木 一郎")).findByText("管理者")).toBeTruthy();

    await user.click(within(await memberRow("鈴木 一郎")).getByRole("button", { name: "管理者から外す" }));
    await waitFor(async () => expect(within(await memberRow("鈴木 一郎")).queryByText("管理者")).toBeNull());

    await user.click(within(await memberRow("鈴木 一郎")).getByRole("button", { name: "外す" }));
    await waitFor(async () => expect(within(await members()).queryByText(/鈴木 一郎/)).toBeNull());
    expect((api.handle("GET", "/api/v3/groups/group-mockSales01").body as { members: number[] }).members).toEqual([2, 3]);
  });

  it("shows why the last manager cannot leave", async () => {
    const user = userEvent.setup();
    renderApp("/groups/group-mockSales01", "user");

    await user.click(within(await memberRow("山田 太郎")).getByRole("button", { name: "抜ける" }));

    expect((await within(section("メンバー")).findByRole("alert")).textContent).toBe(
      "[UGR009] 最後の管理者は外せません。先にほかの人を管理者にしてください。",
    );
  });

  it("offers a member only to leave, and goes back to the list after leaving", async () => {
    const user = userEvent.setup();
    const { router } = renderApp("/groups/group-mockGeneral01", "user");

    const suzuki = await memberRow("鈴木 一郎");
    expect(within(suzuki).queryByRole("button")).toBeNull();
    expect(screen.queryByLabelText("メンバーに足すユーザー")).toBeNull();
    expect(screen.queryByLabelText("グループに入れるシステムユーザー")).toBeNull();

    await user.click(within(await memberRow("山田 太郎")).getByRole("button", { name: "抜ける" }));

    await waitFor(() => expect(router.state.location.pathname).toBe("/groups"));
    const list = await screen.findByRole("list", { name: "グループ一覧" });
    await waitFor(() => expect(within(list).queryByText("総務の共有")).toBeNull());
  });

  it("lets a system user's manager take it out of a group they do not manage", async () => {
    const user = userEvent.setup();
    renderApp("/groups/group-mockGeneral01", "user");

    const systemUsers = await screen.findByRole("list", { name: "システムユーザー" });
    await user.click(within(within(systemUsers).getByText("batch-server").closest("li")!).getByRole("button", { name: "外す" }));

    expect(await within(section("システムユーザー")).findByText("入っているシステムユーザーはありません。")).toBeTruthy();
  });

  it("lets a manager take out a system user and put it back", async () => {
    const user = userEvent.setup();
    renderApp("/groups/group-mockSales01", "user");

    const systemUsers = await screen.findByRole("list", { name: "システムユーザー" });
    await user.click(within(within(systemUsers).getByText("report-job").closest("li")!).getByRole("button", { name: "外す" }));
    await within(section("システムユーザー")).findByText("入っているシステムユーザーはありません。");

    // Only the system users they manage too (ADR-022 §4).
    const options = within(screen.getByLabelText("グループに入れるシステムユーザー"))
      .getAllByRole("option")
      .map((o) => o.textContent);
    expect(options).toEqual([
      "システムユーザーを選ぶ",
      "report-job（sysuser-1m0TLAji）",
      "batch-server（sysuser-8J1YBpZn）",
      "alert-relay（sysuser-mockMon02）",
    ]);
    await user.selectOptions(screen.getByLabelText("グループに入れるシステムユーザー"), "sysuser-1m0TLAji");
    await user.click(screen.getByRole("button", { name: "グループに入れる" }));
    expect(await within(await screen.findByRole("list", { name: "システムユーザー" })).findByText("report-job")).toBeTruthy();
  });

  it("shows why a system user in another group cannot be put in", async () => {
    const user = userEvent.setup();
    renderApp("/groups/group-mockInfra01", "admin");
    await members();

    await user.selectOptions(screen.getByLabelText("グループに入れるシステムユーザー"), "sysuser-8J1YBpZn");
    await user.click(screen.getByRole("button", { name: "グループに入れる" }));

    expect((await within(section("システムユーザー")).findByRole("alert")).textContent).toMatch(/^\[UGR013\]/);
  });
});
