import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import { renderApp } from "@/test/render";

// A new password signs out every other device. The apps that run while the person is away go on, and
// the person is told which (ADR-027 §5).
describe("changing the password", () => {
  const change = async () => {
    const user = userEvent.setup();
    expect(await screen.findByText("変更すると、この端末のほかは、すべてサインアウトされます。")).toBeTruthy();
    await user.type(screen.getByLabelText("古いパスワード"), "old-password");
    await user.type(screen.getByLabelText("新しいパスワード"), "new-password");
    await user.type(screen.getByLabelText("新しいパスワード (確認)"), "new-password");
    await user.click(screen.getByRole("button", { name: "変更" }));
    expect((await screen.findByRole("status")).textContent).toContain("パスワードを変更しました");
    expect(screen.queryByRole("button", { name: "変更" })).toBeNull();
    return user;
  };

  it("names the apps that go on, and leads to where they are stopped", async () => {
    renderApp("/update-password", "user");
    const user = await change();
    const note = (await screen.findByText("監視")).closest<HTMLElement>("[role=note]")!;
    expect(note.textContent).toContain("動き続けています");
    expect(within(note).queryByText("社内 Wiki")).toBeNull();

    await user.click(within(note).getByRole("link", { name: "あなたの代わりに動けるアプリを見る" }));
    expect(await screen.findByRole("button", { name: "「監視」：取り消す" })).toBeTruthy();
  });

  it("speaks only of the devices while OIDC is off", async () => {
    renderApp("/update-password", "user", { secretsEnabled: true, oidcEnabled: false });
    await change();
    expect(screen.queryByRole("note")).toBeNull();
  });
});
