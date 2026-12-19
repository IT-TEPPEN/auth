import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { renderApp } from "@/test/render";

type TApi = { handle: (m: string, u: string) => { status: number; body?: unknown } };
const systemUserIds = (api: TApi) =>
  (api.handle("GET", "/api/v2/system-users").body as { system_users: { id: string }[] }).system_users.map((s) => s.id);

// An admin deletes a user for good (ADR-013); deleted users only appear in their own list.
describe("deleting users", () => {
  it("moves a user to the deleted list, where it can no longer be changed", async () => {
    vi.spyOn(window, "confirm").mockReturnValue(true);
    renderApp("/admin/users", "admin");
    const user = userEvent.setup();

    const sato = (await screen.findByText("sato@example.com")).closest("tr")!;
    await user.click(within(sato as HTMLElement).getByRole("button", { name: "削除" }));
    await waitFor(() => expect(screen.queryByText("sato@example.com")).toBeNull());

    await user.click(screen.getByRole("tab", { name: /^削除済み/ }));
    const deleted = (await screen.findByText("sato@example.com")).closest("tr")!;
    expect(within(deleted as HTMLElement).getByText("削除済み")).toBeTruthy();
    expect(within(deleted as HTMLElement).queryByRole("button")).toBeNull();
  });

  it("changes nothing when the admin cancels", async () => {
    vi.spyOn(window, "confirm").mockReturnValue(false);
    renderApp("/admin/users", "admin");
    const user = userEvent.setup();

    const sato = (await screen.findByText("sato@example.com")).closest("tr")!;
    await user.click(within(sato as HTMLElement).getByRole("button", { name: "削除" }));

    expect(screen.getByText("sato@example.com")).toBeTruthy();
  });
});

// Deleting the only manager of system users asks again, and deletes them too if confirmed (ADR-013).
describe("deleting the only manager of system users", () => {
  it("deletes the system users too when the admin confirms", async () => {
    const confirm = vi.spyOn(window, "confirm").mockReturnValue(true);
    const { api } = renderApp("/admin/users", "admin");
    const user = userEvent.setup();

    const yamada = (await screen.findByText("yamada@example.com")).closest("tr")!;
    await user.click(within(yamada as HTMLElement).getByRole("button", { name: "削除" }));
    await waitFor(() => expect(screen.queryByText("yamada@example.com")).toBeNull());

    expect(confirm).toHaveBeenCalledTimes(2);
    expect(confirm.mock.calls[1][0]).toContain("・report-job（sysuser-1m0TLAji）");
    expect(confirm.mock.calls[1][0]).toContain("・営業部の共有");
    expect(systemUserIds(api)).not.toContain("sysuser-1m0TLAji");
    const sales = api.handle("GET", "/api/v3/groups/group-mockSales01").body as { members: number[]; managers: number[] };
    expect(sales.members).toEqual([3]);
    expect(sales.managers).toEqual([]);
  });

  it("changes nothing when the admin declines to delete them", async () => {
    vi.spyOn(window, "confirm").mockReturnValueOnce(true).mockReturnValueOnce(false);
    const alert = vi.spyOn(window, "alert").mockImplementation(() => {});
    const { api } = renderApp("/admin/users", "admin");
    const user = userEvent.setup();

    const yamada = (await screen.findByText("yamada@example.com")).closest("tr")!;
    await user.click(within(yamada as HTMLElement).getByRole("button", { name: "削除" }));

    await waitFor(() => expect(within(yamada as HTMLElement).getByRole("button", { name: "削除" })).toHaveProperty("disabled", false));
    expect(screen.getByText("yamada@example.com")).toBeTruthy();
    expect(systemUserIds(api)).toContain("sysuser-1m0TLAji");
    expect(alert).not.toHaveBeenCalled();
  });
});
