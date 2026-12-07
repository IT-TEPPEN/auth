import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { renderApp } from "@/test/render";

// The list and the chosen system user share one screen (no page per step).
describe("system user screen", () => {
  it("opens a system user from the list beside it", async () => {
    renderApp("/developer-menu", "user");
    const user = userEvent.setup();

    const list = await screen.findByRole("list", { name: "システムユーザー一覧" });
    await user.click(within(list).getByText("batch-server"));

    expect(await screen.findByRole("heading", { name: "batch-server" })).toBeTruthy();
    expect(screen.getByText("https://app1.example.com")).toBeTruthy();
    expect(screen.getByRole("list", { name: "システムユーザー一覧" })).toBeTruthy();
  });

  it("issues an access key in place and shows its value once", async () => {
    vi.spyOn(window, "alert").mockImplementation(() => {});
    renderApp("/developer-menu?action=detail&system-user-id=sysuser-1m0TLAji", "user");
    const user = userEvent.setup();

    await user.click(await screen.findByRole("button", { name: "アクセスキーを発行" }));
    const form = screen.getByRole("form", { name: "アクセスキーの発行" });
    await user.type(within(form).getByLabelText("キー名"), "nightly");
    await user.click(within(form).getByRole("button", { name: "発行する" }));

    const key = (await screen.findByLabelText("発行したアクセスキー")) as HTMLInputElement;
    expect(key.value).not.toBe("");

    await user.click(screen.getByRole("button", { name: "閉じる" }));
    await waitFor(() => expect(screen.queryByLabelText("発行したアクセスキー")).toBeNull());
    expect(await screen.findByText("nightly")).toBeTruthy();
  });

  it("opens a new system user right after creating it", async () => {
    vi.spyOn(window, "alert").mockImplementation(() => {});
    renderApp("/developer-menu", "user");
    const user = userEvent.setup();

    await user.click(await screen.findByRole("button", { name: "システムユーザーを作る" }));
    const form = screen.getByRole("form", { name: "システムユーザーの作成" });
    await user.type(within(form).getByLabelText("名前"), "new-job");
    await user.click(within(form).getByRole("button", { name: "作成する" }));

    expect(await screen.findByRole("heading", { name: "new-job" })).toBeTruthy();
    const list = screen.getByRole("list", { name: "システムユーザー一覧" });
    await within(list).findByText("new-job");
  });
});
