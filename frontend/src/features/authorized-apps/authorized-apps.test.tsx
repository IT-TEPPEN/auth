import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { renderApp } from "@/test/render";

// A person sees every app that can act for them, whoever allowed it, and stops it (ADR-026 §5).
describe("the apps that can act for the person", () => {
  afterEach(() => vi.restoreAllMocks());
  const row = async (name: string) => (await screen.findByText(name)).closest("tr")!;

  it("shows who allowed each app and what it can do", async () => {
    renderApp("/management-session", "user");
    const wiki = await row("社内 Wiki");
    expect(within(wiki).getByText("管理者未確認")).toBeTruthy();
    expect(within(wiki).getByText("あなた")).toBeTruthy();
    expect(within(wiki).getByText("メールアドレス")).toBeTruthy();
    expect(within(await row("経費精算")).getByText("管理者")).toBeTruthy();
    const monitoring = await row("監視");
    expect(within(monitoring).getByText("管理者とあなた")).toBeTruthy();
    expect(within(monitoring).getByText(/あなたがいないときも/)).toBeTruthy();
  });

  it("stops an app once confirmed, saying what happens next", async () => {
    const user = userEvent.setup();
    const confirm = vi.spyOn(window, "confirm").mockReturnValueOnce(false).mockReturnValue(true);
    renderApp("/management-session", "user");

    const button = await screen.findByRole("button", { name: "「社内 Wiki」：取り消す" });
    await user.click(button);
    expect(confirm.mock.calls[0][0]).toContain("もう一度許可を尋ねられます");
    expect(screen.getByText("社内 Wiki")).toBeTruthy();
    await user.click(button);
    await waitFor(() => expect(screen.queryByText("社内 Wiki")).toBeNull());

    await user.click(screen.getByRole("button", { name: "「経費精算」：今のトークンを止める" }));
    expect(confirm.mock.lastCall![0]).toContain("尋ねられずにサインインできます");
    await waitFor(() => expect(screen.queryByText("経費精算")).toBeNull());
    await user.click(screen.getByRole("button", { name: "「監視」：取り消す" }));
    expect(await screen.findByText("あなたの代わりに動けるアプリはありません。")).toBeTruthy();
  });

  it("is not there while OIDC is off", async () => {
    renderApp("/management-session", "user", { secretsEnabled: true, oidcEnabled: false });
    await screen.findAllByText("セッション管理");
    await waitFor(() => expect(screen.queryByText("あなたの代わりに動けるアプリ")).toBeNull());
  });
});
