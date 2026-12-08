import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { renderApp } from "@/test/render";

const detail = "/developer-menu?action=detail&system-user-id=sysuser-1m0TLAji";

// Managers of a system user are added and removed on its detail screen (ADR-013).
describe("system user managers", () => {
  it("adds a manager and removes one, but not the last", async () => {
    vi.spyOn(window, "confirm").mockReturnValue(true);
    const alert = vi.spyOn(window, "alert").mockImplementation(() => {});
    renderApp(detail, "admin");
    const user = userEvent.setup();

    const list = await screen.findByRole("list", { name: "管理者" });
    await within(list).findByText(/山田 太郎（yamada@example.com）・作成者/);

    const select = screen.getByLabelText("管理者に追加するユーザー");
    // Deactivated users cannot be managers, and managers are not offered again.
    expect(within(select).queryByText(/takahashi@example.com/)).toBeNull();
    expect(within(select).queryByText(/yamada@example.com/)).toBeNull();

    await user.selectOptions(select, "3");
    await user.click(screen.getByRole("button", { name: "管理者に追加" }));
    await within(list).findByText(/佐藤 花子/);

    const yamada = within(list).getByText(/yamada@example.com/).closest("li")!;
    await user.click(within(yamada as HTMLElement).getByRole("button", { name: "外す" }));
    await waitFor(() => expect(within(list).queryByText(/yamada@example.com/)).toBeNull());

    const sato = within(list).getByText(/佐藤 花子/).closest("li")!;
    await user.click(within(sato as HTMLElement).getByRole("button", { name: "外す" }));
    await waitFor(() => expect(alert).toHaveBeenCalledWith("[USU007] 最後の管理者は外せません。"));
    expect(within(list).getByText(/佐藤 花子/)).toBeTruthy();
  });
});

// A manager stops a system user and starts it again (ADR-013).
describe("stopping a system user", () => {
  it("toggles between stopped and running", async () => {
    vi.spyOn(window, "confirm").mockReturnValue(true);
    vi.spyOn(window, "alert").mockImplementation(() => {});
    renderApp(detail, "user");
    const user = userEvent.setup();

    await user.click(await screen.findByRole("button", { name: "止める" }));
    // Both the list and the detail show it.
    expect(await screen.findAllByText("停止中")).toHaveLength(2);

    await user.click(screen.getByRole("button", { name: "動かす" }));
    await waitFor(() => expect(screen.queryAllByText("停止中")).toHaveLength(0));
  });
});
