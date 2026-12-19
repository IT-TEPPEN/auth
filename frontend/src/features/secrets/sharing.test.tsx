import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { renderApp } from "@/test/render";

const shares = () => screen.findByRole("list", { name: "共有したグループ" });
const shareForm = () => screen.getByRole("form", { name: "共有する" });

// Sharing items with other groups (ADR-016 §7).
describe("sharing secret items", () => {
  beforeEach(() => vi.spyOn(window, "confirm").mockReturnValue(true));

  it("lets the owning group's manager share an item, change the share and remove it", async () => {
    const user = userEvent.setup();
    renderApp("/groups/group-mockSales01/secrets/secret-mockSlack01", "user");

    const general = within(await shares()).getByText("総務の共有").closest("li")!;
    expect(within(general).getByText("期限切れ")).toBeTruthy();

    await user.type(within(shareForm()).getByLabelText(/^共有するグループ/), "group-mockSales01");
    await user.click(within(shareForm()).getByRole("button", { name: "共有する" }));
    expect((await screen.findByRole("alert")).textContent).toMatch(/^\[USE010\]/);

    await user.clear(within(shareForm()).getByLabelText(/^共有するグループ/));
    await user.type(within(shareForm()).getByLabelText(/^共有するグループ/), "group-mockInfra01");
    await user.click(within(shareForm()).getByRole("button", { name: "共有する" }));
    // A group the user is not in is named by its ID only.
    const infra = (await within(await shares()).findByText("group-mockInfra01")).closest("li")!;
    expect(within(infra).getByText("ほかのグループ")).toBeTruthy();
    expect(within(infra).getByText("期限なし")).toBeTruthy();

    await user.click(within(general).getByRole("button", { name: "共有を外す" }));
    await waitFor(async () => expect(within(await shares()).queryByText("総務の共有")).toBeNull());
  });

  it("shows an item shared with the group as read only, and lets its manager decline it", async () => {
    const user = userEvent.setup();
    const { router } = renderApp("/groups/group-mockSales01/secrets/secret-mockAws01", "user");

    expect(await screen.findByText(/「ほかのグループ」から共有された項目です/)).toBeTruthy();
    expect(screen.queryByRole("button", { name: "差し替える" })).toBeNull();
    expect(screen.queryByRole("region", { name: "管理" })).toBeNull();
    expect(screen.queryByRole("form", { name: "共有する" })).toBeNull();

    await user.click(within(await shares()).getByRole("button", { name: "共有を外す" }));
    await waitFor(() => expect(router.state.location.pathname).toBe("/groups/group-mockSales01"));
    const items = await screen.findByRole("list", { name: "グループの秘密の項目" });
    await waitFor(() => expect(within(items).queryByText("AWS のデプロイ用キー")).toBeNull());
  });

  it("does not let a member of the group it is shared with remove the share", async () => {
    renderApp("/groups/group-mockGeneral01/secrets/secret-mockSlack01", "user");

    expect(within(await shares()).getByText("総務の共有")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "共有を外す" })).toBeNull();
  });

  it("opens an item shared with the user's group beside that group", async () => {
    const { router } = renderApp("/groups/group-mockGeneral01/secrets/secret-mockAws01", "user");

    await waitFor(() => expect(router.state.location.pathname).toBe("/groups/group-mockSales01/secrets/secret-mockAws01"));
  });
});
