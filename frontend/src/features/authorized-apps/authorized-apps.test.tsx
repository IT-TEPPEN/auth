import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import { renderApp } from "@/test/render";
import { lastUsed } from "./last-used";

// A person sees every app that can act for them, whoever allowed it, and stops it (ADR-026 §5).
describe("the apps that can act for the person", () => {
  const row = async (name: string) => (await screen.findByRole("heading", { name })).closest("li")!;

  it("shows who allowed each app and what it can do", async () => {
    renderApp("/management-session", "user");
    const wiki = await row("社内 Wiki");
    expect(within(wiki).getByText("未承認")).toBeTruthy();
    expect(wiki.textContent).toContain("あなたが許可");
    expect(wiki.textContent).toContain("最後に使ったのは 今日");
    expect(within(wiki).getByText("メールアドレス")).toBeTruthy();
    expect(within(wiki).getByText("あなたの名前で経費を申請する").closest("div")!.textContent).toContain("経費精算");
    expect((await row("経費精算")).textContent).toContain("管理者が許可");
    const monitoring = await row("監視");
    expect(monitoring.textContent).toContain("管理者とあなたが許可");
    expect(within(monitoring).getByText("あなたがいないときも動く")).toBeTruthy();
  });

  it("stops an app once confirmed, saying what happens next", async () => {
    const user = userEvent.setup();
    renderApp("/management-session", "user");
    const open = async (button: string) => {
      await user.click(await screen.findByRole("button", { name: button }));
      return screen.getByRole("dialog");
    };

    let dialog = await open("「社内 Wiki」：取り消す");
    expect(dialog.textContent).toContain("もう一度許可を尋ねられます");
    await user.click(within(dialog).getByRole("button", { name: "やめる" }));
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(screen.getByRole("heading", { name: "社内 Wiki" })).toBeTruthy();

    dialog = await open("「社内 Wiki」：取り消す");
    await user.click(within(dialog).getByRole("button", { name: "取り消す" }));
    await waitFor(() => expect(screen.queryByRole("heading", { name: "社内 Wiki" })).toBeNull());

    dialog = await open("「経費精算」：今のトークンを止める");
    expect(dialog.textContent).toContain("尋ねられずにサインインできます");
    await user.click(within(dialog).getByRole("button", { name: "今のトークンを止める" }));
    dialog = await open("「監視」：取り消す");
    expect(dialog.textContent).toContain("あなたがいないときに動くには、もう一度許可が要ります");
    await user.click(within(dialog).getByRole("button", { name: "取り消す" }));
    expect(await screen.findByText("あなたの代わりに動けるアプリはありません。")).toBeTruthy();
  });

  it("is not there while OIDC is off", async () => {
    renderApp("/management-session", "user", { secretsEnabled: true, oidcEnabled: false });
    await screen.findByText("app1");
    expect(screen.queryByText("あなたの代わりに動けるアプリ")).toBeNull();
  });

  it("counts calendar days", () => {
    const now = new Date(2026, 11, 28, 0, 30);
    expect(lastUsed(new Date(2026, 11, 28, 0, 10).toISOString(), now)).toBe("今日");
    expect(lastUsed(new Date(2026, 11, 27, 23, 50).toISOString(), now)).toBe("昨日");
    expect(lastUsed(new Date(2026, 11, 25, 9, 0).toISOString(), now)).toBe("3 日前");
  });
});
