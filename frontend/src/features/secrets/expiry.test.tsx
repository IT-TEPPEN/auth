import { screen, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { renderApp } from "@/test/render";

// The server tells whether an item is expiring (ADR-016 §9); the screens mark it and gather such items.
describe("items whose secret expires", () => {
  // The AWS key of the fixtures expires on 2027-03-31: within 30 days of this.
  beforeEach(() => vi.useFakeTimers({ toFake: ["Date"], now: new Date("2027-03-15T00:00:00Z") }));
  afterEach(() => vi.useRealTimers());

  it("gathers the expiring items above the list, and marks them", async () => {
    renderApp("/secrets", "user");

    const needing = await screen.findByRole("region", { name: "期限が近い・切れた項目" });
    expect(within(needing).getByText("期限が近い・切れた項目が 1 件あります")).toBeTruthy();
    const aws = within(needing).getByRole("link", { name: /AWS のデプロイ用キー/ });
    expect(within(aws).getByText("期限が近い")).toBeTruthy();
    // Shared by a group the user is not in: its owners make the new secret.
    expect(within(needing).getByText(/持ち主のグループに知らせてください/)).toBeTruthy();
    const all = screen.getByRole("list", { name: "秘密の項目一覧" });
    expect(within(within(all).getByRole("link", { name: /AWS のデプロイ用キー/ })).getByText("期限が近い")).toBeTruthy();
    expect(within(within(all).getByRole("link", { name: /CRM の管理者アカウント/ })).queryByText("期限が近い")).toBeNull();
  });

  it("tells how many days are left on the item", async () => {
    renderApp("/groups/group-mockSales01/secrets/secret-mockAws01", "user");

    expect(await screen.findByText("あと 16 日")).toBeTruthy();
    expect(screen.getAllByText("期限が近い").length).toBeGreaterThan(0);
  });

  it("marks an expired item, and shows no gathering when none needs a new secret", async () => {
    vi.setSystemTime(new Date("2027-04-01T00:00:00Z"));
    const { unmount } = renderApp("/secrets", "user");
    const needing = await screen.findByRole("region", { name: "期限が近い・切れた項目" });
    expect(within(needing).getByText("期限切れ")).toBeTruthy();
    unmount();

    vi.setSystemTime(new Date("2027-01-01T00:00:00Z"));
    renderApp("/secrets", "user");
    await screen.findByRole("list", { name: "秘密の項目一覧" });
    expect(screen.queryByRole("region", { name: "期限が近い・切れた項目" })).toBeNull();
  });
});
