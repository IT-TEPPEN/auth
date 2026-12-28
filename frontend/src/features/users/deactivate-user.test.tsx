import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { renderApp } from "@/test/render";

// An admin stops a user and brings them back (ADR-013); deactivated users leave the default list.
describe("deactivating users", () => {
  it("moves a user between the active and the deactivated list", async () => {
    vi.spyOn(window, "confirm").mockReturnValue(true);
    renderApp("/admin/users", "admin");
    const user = userEvent.setup();

    const yamada = (await screen.findByText("yamada@example.com")).closest("tr")!;
    expect(screen.queryByText("takahashi@example.com")).toBeNull();

    await user.click(within(yamada as HTMLElement).getByRole("button", { name: "無効にする" }));
    await waitFor(() => expect(screen.queryByText("yamada@example.com")).toBeNull());

    await user.click(screen.getByRole("tab", { name: /^無効/ }));
    const listed = (await screen.findByText("yamada@example.com")).closest("tr")!;
    expect(screen.getByText("takahashi@example.com")).toBeTruthy();

    await user.click(within(listed as HTMLElement).getByRole("button", { name: "有効に戻す" }));
    await waitFor(() => expect(screen.queryByText("yamada@example.com")).toBeNull());
  });

  it("changes nothing when the admin cancels", async () => {
    vi.spyOn(window, "confirm").mockReturnValue(false);
    renderApp("/admin/users", "admin");
    const user = userEvent.setup();

    const yamada = (await screen.findByText("yamada@example.com")).closest("tr")!;
    await user.click(within(yamada as HTMLElement).getByRole("button", { name: "無効にする" }));

    expect(screen.getByText("yamada@example.com")).toBeTruthy();
  });
});

// Deactivating the only manager of running system users asks again, and stops them if confirmed (ADR-013).
describe("deactivating the only manager of system users", () => {
  const systemUser = (api: { handle: (m: string, u: string) => { body?: unknown } }) =>
    api.handle("GET", "/api/v3/system-users/sysuser-1m0TLAji").body as { is_active: boolean };

  it("stops the system users too when the admin confirms", async () => {
    const confirm = vi.spyOn(window, "confirm").mockReturnValue(true);
    const { api } = renderApp("/admin/users", "admin");
    const user = userEvent.setup();

    const yamada = (await screen.findByText("yamada@example.com")).closest("tr")!;
    await user.click(within(yamada as HTMLElement).getByRole("button", { name: "無効にする" }));
    await waitFor(() => expect(screen.queryByText("yamada@example.com")).toBeNull());

    expect(confirm).toHaveBeenCalledTimes(2);
    expect(confirm.mock.calls[1][0]).toContain("・report-job（sysuser-1m0TLAji）");
    expect(confirm.mock.calls[1][0]).toContain("・batch-server（sysuser-8J1YBpZn）");
    expect(confirm.mock.calls[1][0]).toContain("・営業部の共有");
    expect(systemUser(api).is_active).toBe(false);
  });

  it("changes nothing when the admin declines to stop them", async () => {
    vi.spyOn(window, "confirm").mockReturnValueOnce(true).mockReturnValueOnce(false);
    const alert = vi.spyOn(window, "alert").mockImplementation(() => {});
    const { api } = renderApp("/admin/users", "admin");
    const user = userEvent.setup();

    const yamada = (await screen.findByText("yamada@example.com")).closest("tr")!;
    await user.click(within(yamada as HTMLElement).getByRole("button", { name: "無効にする" }));

    await waitFor(() => expect(within(yamada as HTMLElement).getByRole("button", { name: "無効にする" })).toHaveProperty("disabled", false));
    expect(screen.getByText("yamada@example.com")).toBeTruthy();
    expect(systemUser(api).is_active).toBe(true);
    expect(alert).not.toHaveBeenCalled();
  });
});

// The only owner of apps is named too, and the apps stay as they are (ADR-026).
describe("deactivating the only owner of apps", () => {
  it("names the apps", async () => {
    const confirm = vi.spyOn(window, "confirm").mockReturnValue(true);
    const { api } = renderApp("/admin/users", "admin");
    api.handle("DELETE", "/api/v3/apps/app-a1b2c3d4/owners/3");
    const user = userEvent.setup();

    const yamada = (await screen.findByText("yamada@example.com")).closest("tr")!;
    await user.click(within(yamada as HTMLElement).getByRole("button", { name: "無効にする" }));
    await waitFor(() => expect(screen.queryByText("yamada@example.com")).toBeNull());

    expect(confirm.mock.calls[1][0]).toContain("・社内 Wiki（app-a1b2c3d4）");
    expect((api.handle("GET", "/api/v3/apps/app-a1b2c3d4").body as { owners: number[] }).owners).toEqual([2]);
  });
});
