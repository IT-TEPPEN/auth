import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { renderApp } from "@/test/render";

const form = () => screen.getByRole("form", { name: "グループの変更" });

// Changing a group's name and description, and deleting it (ADR-022).
describe("changing and deleting a group", () => {
  beforeEach(() => vi.spyOn(window, "confirm").mockReturnValue(true));
  afterEach(() => vi.restoreAllMocks());

  it("changes the name and the description", async () => {
    const user = userEvent.setup();
    renderApp("/groups/group-mockSales01", "user");

    await user.click(await screen.findByRole("button", { name: "変える" }));
    await user.clear(within(form()).getByLabelText(/^名前/));
    await user.type(within(form()).getByLabelText(/^名前/), "営業部");
    await user.clear(within(form()).getByLabelText(/^説明/));
    await user.click(within(form()).getByRole("button", { name: "保存する" }));

    expect(await screen.findByRole("heading", { name: "営業部" })).toBeTruthy();
    expect(screen.queryByText("営業部で使う外部サービスの鍵")).toBeNull();
    expect(within(await screen.findByRole("list", { name: "グループ一覧" })).getByRole("link", { name: /^営業部/ })).toBeTruthy();
  });

  it("shows an input error under its input", async () => {
    const user = userEvent.setup();
    renderApp("/groups/group-mockSales01", "user");

    await user.click(await screen.findByRole("button", { name: "変える" }));
    await user.clear(within(form()).getByLabelText(/^名前/));
    await user.click(within(form()).getByRole("button", { name: "保存する" }));

    expect(await within(form()).findByText("入力してください。")).toBeTruthy();
    expect(within(form()).queryByRole("alert")).toBeNull();
  });

  it("refuses a change made on a group that has changed since", async () => {
    const user = userEvent.setup();
    const { api } = renderApp("/groups/group-mockSales01", "user");

    await user.click(await screen.findByRole("button", { name: "変える" }));
    api.handle("PATCH", "/api/v3/groups/group-mockSales01", { name: "ほかの人の変更", version: 1 });
    await user.type(within(form()).getByLabelText(/^名前/), "!");
    await user.click(within(form()).getByRole("button", { name: "保存する" }));

    expect((await within(form()).findByRole("alert")).textContent).toMatch(/^\[UGR005\]/);
  });

  it("deletes the group and goes back to the list", async () => {
    const user = userEvent.setup();
    const { router, api } = renderApp("/groups/group-mockSales01", "user");
    for (const id of ["secret-mockSlack01", "secret-mockCrm01"]) api.handle("DELETE", `/api/v3/secrets/${id}`);
    api.handle("DELETE", "/api/v3/secrets/secret-mockAws01/shares/group-mockSales01");

    await user.click(await screen.findByRole("button", { name: "消す" }));

    await waitFor(() => expect(router.state.location.pathname).toBe("/groups"));
    const list = await screen.findByRole("list", { name: "グループ一覧" });
    await waitFor(() => expect(within(list).queryByText("営業部の共有")).toBeNull());
  });

  it("says why a group with secret items left is not deleted", async () => {
    const user = userEvent.setup();
    renderApp("/groups/group-mockSales01", "user");

    await user.click(await screen.findByRole("button", { name: "消す" }));

    expect((await screen.findByRole("alert")).textContent).toMatch(/^\[UGR015\]/);
  });

  it("offers neither to a member who does not manage the group", async () => {
    renderApp("/groups/group-mockGeneral01", "user");

    await screen.findByRole("heading", { name: "総務の共有" });
    expect(screen.queryByRole("button", { name: "変える" })).toBeNull();
    expect(screen.queryByRole("button", { name: "消す" })).toBeNull();
  });
});
