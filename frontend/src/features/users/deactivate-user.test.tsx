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

    await user.selectOptions(screen.getByLabelText("表示"), "deactivated");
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
