import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import { renderApp } from "@/test/render";

// A new password signs out every other device, and stops the apps that run while the person is away
// (ADR-027 §5).
describe("changing the password", () => {
  const change = async () => {
    const user = userEvent.setup();
    await user.type(screen.getByLabelText("古いパスワード"), "old-password");
    await user.type(screen.getByLabelText("新しいパスワード"), "new-password");
    await user.type(screen.getByLabelText("新しいパスワード (確認)"), "new-password");
    await user.click(screen.getByRole("button", { name: "変更" }));
    return screen.findByRole("status");
  };

  it("names the apps that stop, before and after", async () => {
    renderApp("/update-password", "user");
    const before = await screen.findByText("監視");
    const note = before.closest<HTMLElement>("[role=note]")!;
    expect(note.textContent).toContain("この端末のほかは、すべてサインアウトされます");
    expect(within(note).queryByText("社内 Wiki")).toBeNull();

    const done = await change();
    expect(done.textContent).toContain("パスワードを変更しました");
    expect(within(done).getByText("監視")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "変更" })).toBeNull();
  });

  it("speaks only of the devices while OIDC is off", async () => {
    renderApp("/update-password", "user", { secretsEnabled: true, oidcEnabled: false });
    expect((await screen.findByRole("note")).textContent).toBe("変更すると、この端末のほかは、すべてサインアウトされます。");
    expect((await change()).textContent).not.toContain("アプリ");
  });
});
