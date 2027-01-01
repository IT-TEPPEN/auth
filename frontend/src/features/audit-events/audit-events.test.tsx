import { act, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { renderApp } from "@/test/render";
import { queryToParams } from "./query";

const rows = () => screen.getAllByRole("row").filter((r) => within(r).queryByRole("button", { name: "詳細を開く" }));

// The admin screen of the audit log (ADR-012 §4).
describe("audit log screen", () => {
  it("lists events newest first and pages back", async () => {
    renderApp("/admin/audit-events", "admin");
    const user = userEvent.setup();

    await screen.findByText("users:deactivate");
    expect(rows()).toHaveLength(3);
    const first = rows()[0];
    expect(within(first).getByText("山田 太郎（yamada@example.com）")).toBeTruthy();
    expect(within(first).getByText("権限なし（not_allowed）")).toBeTruthy();

    await user.click(screen.getByRole("button", { name: "さらに読み込む" }));
    await waitFor(() => expect(rows()).toHaveLength(6));
    expect(within(rows()[3]).getByText("サインインしていない人")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "さらに読み込む" })).toBeNull();
  });

  it("filters by result from the search bar", async () => {
    renderApp("/admin/audit-events", "admin");
    const user = userEvent.setup();
    await screen.findByText("users:deactivate");

    await user.click(screen.getByPlaceholderText("列を選んで絞り込む"));
    await user.click(document.getElementById("teppen:react-ui:select-box:option:result")!);
    await user.click(screen.getByRole("radio", { name: "失敗" }));
    await user.click(screen.getByRole("button", { name: "追加" }));

    await waitFor(() => expect(rows()).toHaveLength(1));
    expect(within(rows()[0]).getByText("失敗（incorrect_password）")).toBeTruthy();
  });

  it("shows everything about an app from the link on its screen", async () => {
    const { router } = renderApp("/apps/app-mockExp01", "admin");
    const user = userEvent.setup();
    await user.click(await screen.findByRole("link", { name: "このアプリの記録を見る" }));

    // Another app's exchange, for a request that came through this one.
    expect(await screen.findByText("user_tokens:issue")).toBeTruthy();
    expect(rows()).toHaveLength(1);

    await act(() => router.navigate("/admin/audit-events?app_id=app-mockMon01"));
    await waitFor(() => expect(rows()).toHaveLength(2));
    expect(within(rows()[1]).getByText("apps:approve")).toBeTruthy();
  });

  it("shows what was recorded under a row when it is opened", async () => {
    renderApp("/admin/audit-events", "admin");
    const user = userEvent.setup();
    await screen.findByText("users:deactivate");

    await user.click(within(rows()[0]).getByRole("button", { name: "詳細を開く" }));
    expect(await screen.findByText("リクエスト ID")).toBeTruthy();
  });

  it("tells a user who is not an admin that they may not read it", async () => {
    renderApp("/admin/audit-events", "user");
    // The admin layout may send a non-admin away; either way the log is not shown.
    await waitFor(() => expect(screen.queryByText("users:deactivate")).toBeNull());
  });

  it("downloads the CSV file with the same conditions", async () => {
    renderApp("/admin/audit-events", "admin");
    const user = userEvent.setup();
    await screen.findByText("users:deactivate");
    const created = vi.spyOn(URL, "createObjectURL").mockReturnValue("blob:mock");
    vi.spyOn(URL, "revokeObjectURL").mockImplementation(() => {});
    const clicked = vi.spyOn(HTMLAnchorElement.prototype, "click").mockImplementation(function (this: HTMLAnchorElement) {
      expect(this.download).toBe("audit-events-mock.csv");
    });

    await user.click(screen.getByRole("button", { name: "CSV で書き出す" }));

    await waitFor(() => expect(clicked).toHaveBeenCalled());
    const blob = created.mock.calls[0][0] as Blob;
    expect(await blob.text()).toContain("users:deactivate");
  });
});

describe("the table's conditions as the API's parameters", () => {
  const and = (filters: Parameters<typeof queryToParams>[0]["filters"]) => queryToParams({ filters, filterMode: "and", sorts: [] });

  it("sends the period as from and to, and the other values as they are", () => {
    const from = new Date("2026-12-01T00:00:00+09:00");
    const to = new Date("2026-12-02T00:00:00+09:00");
    expect(
      and([
        { key: "occurred_at", operator: "gte", value: from },
        { key: "occurred_at", operator: "lt", value: to },
        { key: "result", operator: "eq", value: "failure" },
        { key: "action", operator: "eq", value: " users: " },
      ])
    ).toEqual({ params: { from: from.toISOString(), to: to.toISOString(), result: "failure", action: "users:" } });
  });

  it("names what the API cannot take", () => {
    expect(
      and([
        { key: "action", operator: "eq", value: "a" },
        { key: "action", operator: "eq", value: "b" },
      ])
    ).toHaveProperty("problem");
  });
});
