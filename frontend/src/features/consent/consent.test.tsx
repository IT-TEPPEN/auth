import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { renderApp } from "@/test/render";

// An app no administrator approved asks the person on the consent screen (ADR-026 §5); either way the
// browser goes back to the server, which tells the app.
describe("consent screen", () => {
  let assign: ReturnType<typeof vi.fn>;
  beforeEach(() => {
    assign = vi.fn();
    vi.stubGlobal("location", { ...window.location, assign });
  });
  afterEach(() => vi.unstubAllGlobals());

  it("shows the app, who made it and what it receives, and goes on once allowed", async () => {
    const user = userEvent.setup();
    renderApp("/consent?authorization_request=mock-request-1", "user");

    const section = await screen.findByRole("region", { name: "社内 Wiki に渡すもの" });
    expect(within(section).getByRole("note").textContent).toContain("管理者が確認していません");
    expect(await within(section).findByText(/山田 太郎（yamada@example.com）/)).toBeTruthy();
    expect(within(section).getByText(/佐藤 花子/)).toBeTruthy();
    const received = within(within(section).getByRole("list", { name: "受け取るもの" })).getAllByRole("listitem");
    expect(received.map((li) => li.textContent)).toEqual([
      "メールアドレス",
      "あなたがサインインしたこと（ユーザー ID）",
      "氏名・社員番号・PHS 番号",
      "あなたの所属組織と、そのメンバー",
    ]);

    // Other apps' APIs, in their owners' words; a scope without a description by its name.
    const expenses = within(section).getByRole("heading", { name: "経費精算" }).closest("li")!;
    expect(within(expenses).getAllByRole("listitem").map((li) => li.textContent)).toEqual([
      "あなたの経費の明細を読む",
      "あなたの名前で経費を申請する",
    ]);
    expect(within(section).getByRole("heading", { name: "在庫管理" }).closest("li")!.textContent).toContain("items:read");

    await user.click(within(section).getByRole("button", { name: "許可する" }));
    expect(assign).toHaveBeenCalledWith("/oauth2/authorize/callback?id=mock-request-1");
  });

  it("does not warn of an app an administrator approved, which asks for offline_access", async () => {
    renderApp("/consent?authorization_request=mock-request-2", "user");
    const section = await screen.findByRole("region", { name: "監視 に渡すもの" });
    expect(within(section).getByRole("note").textContent).toContain("管理者が承認したアプリです");
    expect(within(section).queryByText(/確認していません/)).toBeNull();
    expect(within(section).getByText("あなたがいないときも、あなたの権限で動くこと（最長 1 年）")).toBeTruthy();
  });

  it("goes on when refused too, and says so once the request is closed", async () => {
    const user = userEvent.setup();
    const { api } = renderApp("/consent?authorization_request=mock-request-1", "user");

    const section = await screen.findByRole("region", { name: "社内 Wiki に渡すもの" });
    await user.click(within(section).getByRole("button", { name: "許可しない" }));
    expect(assign).toHaveBeenCalledWith("/oauth2/authorize/callback?id=mock-request-1");
    expect(api.handle("GET", "/api/v3/authorization-requests/mock-request-1").status).toBe(404);
  });

  it("tells the person to start again from the app when the request is gone", async () => {
    renderApp("/consent?authorization_request=no-such-request", "user");
    expect((await screen.findByRole("alert")).textContent).toContain("アプリからやり直してください");
    expect(screen.queryByRole("button", { name: "許可する" })).toBeNull();
  });

  it("asks to sign in first", async () => {
    const { router } = renderApp("/consent?authorization_request=mock-request-1", "anonymous");
    await vi.waitFor(() => expect(router.state.location.pathname).toBe("/sign-in"));
    expect(router.state.location.search).toContain(encodeURIComponent("/consent?authorization_request=mock-request-1"));
  });
});
