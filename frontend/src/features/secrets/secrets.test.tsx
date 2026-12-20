import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { renderApp } from "@/test/render";

const groupItems = () => screen.findByRole("list", { name: "グループの秘密の項目" });
const registerForm = () => screen.getByRole("form", { name: "秘密の項目の登録" });

// The secret items (ADR-016), behind SECRETS_ENABLED. No screen shows a secret.
describe("secret items", () => {
  beforeEach(() => vi.spyOn(window, "confirm").mockReturnValue(true));

  it("lists every item the user may use, with its group, and opens it beside the group", async () => {
    const user = userEvent.setup();
    const { router } = renderApp("/secrets", "user");

    const list = await screen.findByRole("list", { name: "秘密の項目一覧" });
    expect(within(list).getAllByRole("link")).toHaveLength(4);
    const crm = within(list).getByRole("link", { name: /CRM の管理者アカウント/ });
    expect(within(crm).getByText("営業部の共有")).toBeTruthy();
    expect(within(crm).getByText("停止中")).toBeTruthy();
    // Shared with a group of the user's by a group they are not in.
    const aws = within(list).getByRole("link", { name: /AWS のデプロイ用キー/ });
    expect(within(aws).getByText("ほかのグループから共有")).toBeTruthy();
    expect(aws.getAttribute("href")).toBe("/groups/group-mockSales01/secrets/secret-mockAws01");

    await user.type(screen.getByRole("searchbox", { name: "秘密の項目を探す" }), "総務");
    await user.click(within(list).getByRole("link", { name: /メール配信の API キー/ }));

    expect(router.state.location.pathname).toBe("/groups/group-mockGeneral01/secrets/secret-mockMail01");
    expect(await screen.findByRole("heading", { name: "メール配信の API キー" })).toBeTruthy();
    expect(within(screen.getByRole("list", { name: "グループ一覧" })).getByRole("link", { name: /総務の共有/ }).getAttribute("aria-current")).toBe(
      "page"
    );
  });

  it("lists a group's items in the group", async () => {
    renderApp("/groups/group-mockSales01", "user");

    const items = await groupItems();
    const slack = within(items).getByRole("link", { name: /Slack のボットトークン/ });
    expect(within(slack).getByText("② システム")).toBeTruthy();
    expect(within(slack).getByText("1 グループに共有")).toBeTruthy();
    expect(within(items).getByRole("link", { name: /AWS のデプロイ用キー/ })).toBeTruthy();
  });

  it("registers an item, showing each refused input under it", async () => {
    const user = userEvent.setup();
    const { router } = renderApp("/groups/group-mockSales01", "user");

    await user.click(await screen.findByRole("link", { name: "登録する" }));
    await user.click(within(registerForm()).getByRole("button", { name: "登録する" }));
    expect(await within(registerForm()).findAllByText("入力してください。")).toHaveLength(2);

    await user.type(within(registerForm()).getByLabelText(/^名前/), "GitLab のトークン");
    await user.type(within(registerForm()).getByLabelText(/^タグ/), "gitlab、ci");
    await user.click(within(registerForm()).getByLabelText(/② システム/));
    await user.click(within(registerForm()).getByRole("button", { name: "属性を足す" }));
    await user.type(within(registerForm()).getByLabelText("属性 1 の名前"), "host");
    await user.type(within(registerForm()).getByLabelText("属性 1 の値"), "gitlab.example.com");
    await user.type(within(registerForm()).getByLabelText("秘密の欄 1 の名前"), "Token");
    const value = within(registerForm()).getByLabelText("秘密の欄 1 の値");
    expect(value.getAttribute("type")).toBe("password");
    await user.type(value, "glpat-xxxx");
    await user.click(within(registerForm()).getByRole("button", { name: "登録する" }));
    expect(await within(registerForm()).findByText("形式が正しくありません。")).toBeTruthy();

    await user.clear(within(registerForm()).getByLabelText("秘密の欄 1 の名前"));
    await user.type(within(registerForm()).getByLabelText("秘密の欄 1 の名前"), "token");
    await user.click(within(registerForm()).getByRole("button", { name: "登録する" }));

    expect(await screen.findByRole("heading", { name: "GitLab のトークン" })).toBeTruthy();
    expect(router.state.location.pathname).toMatch(/^\/groups\/group-mockSales01\/secrets\/secret-/);
    expect(within(screen.getByRole("region", { name: "属性" })).getByText("gitlab.example.com")).toBeTruthy();
    expect(screen.queryByText("glpat-xxxx")).toBeNull();
    expect(screen.getByText("ci")).toBeTruthy();
  });

  it("says why an item of the same name is not registered", async () => {
    const user = userEvent.setup();
    renderApp("/groups/group-mockSales01/secrets/new", "user");

    await user.type(within(await screen.findByRole("form", { name: "秘密の項目の登録" })).getByLabelText(/^名前/), "Slack のボットトークン");
    await user.type(within(registerForm()).getByLabelText("秘密の欄 1 の名前"), "token");
    await user.type(within(registerForm()).getByLabelText("秘密の欄 1 の値"), "xoxb");
    await user.click(within(registerForm()).getByRole("button", { name: "登録する" }));

    expect((await within(registerForm()).findByRole("alert")).textContent).toMatch(/^\[USE005\]/);
  });

  it("lets a member replace the secret, which raises the version", async () => {
    const user = userEvent.setup();
    renderApp("/groups/group-mockGeneral01/secrets/secret-mockMail01", "user");

    await user.click(await screen.findByRole("button", { name: "差し替える" }));
    const form = screen.getByRole("form", { name: "秘密の差し替え" });
    await user.type(within(form).getByLabelText("秘密の欄 1 の名前"), "api_key");
    await user.type(within(form).getByLabelText("秘密の欄 1 の値"), "new-key");
    await user.click(within(form).getByRole("button", { name: "差し替える" }));

    const value = await screen.findByRole("region", { name: "秘密の値" });
    await waitFor(() => expect(within(value).getByText("2")).toBeTruthy());
    expect(screen.queryByText("new-key")).toBeNull();
    // Managing the item is for the group's managers.
    expect(screen.queryByRole("region", { name: "管理" })).toBeNull();
  });

  it("lets a manager change the usage, suspend, resume and delete an item", async () => {
    const user = userEvent.setup();
    const { router } = renderApp("/groups/group-mockSales01/secrets/secret-mockSlack01", "user");

    const manage = await screen.findByRole("region", { name: "管理" });
    await user.selectOptions(within(manage).getByLabelText("使い方"), "mediated");
    await user.click(within(manage).getByRole("button", { name: "使い方を変える" }));
    expect(await screen.findByText("① 仲介", { selector: "span" })).toBeTruthy();

    await user.click(within(manage).getByRole("button", { name: "停止する" }));
    expect(await screen.findByText(/停止中です/)).toBeTruthy();
    await user.click(within(manage).getByRole("button", { name: "再開する" }));
    await waitFor(() => expect(screen.queryByText(/停止中です/)).toBeNull());

    await user.click(within(manage).getByRole("button", { name: "削除する" }));
    await waitFor(() => expect(router.state.location.pathname).toBe("/groups/group-mockSales01"));
    await waitFor(async () => expect(within(await groupItems()).queryByText("Slack のボットトークン")).toBeNull());
  });

  it("says why an item of a group the user is not in is not shown", async () => {
    const { api } = renderApp("/groups/group-mockGeneral01/secrets/secret-mockAws01", "user");
    api.handle("DELETE", "/api/v3/secrets/secret-mockAws01/shares/group-mockSales01");

    expect((await screen.findByRole("alert")).textContent).toMatch(/^\[USE002\]/);
  });

  it("offers the secret items in the account menu only where the server has them", async () => {
    renderApp("/", "user");
    expect(await screen.findByRole("link", { name: "秘密" })).toBeTruthy();
  });

  it("hides the secret items where the server is without them", async () => {
    renderApp("/secrets", "user", { secretsEnabled: false });

    expect((await screen.findByRole("alert")).textContent).toBe("グループは、この環境ではまだ使えません。");
    await waitFor(() => expect(screen.getByRole("link", { name: "セッション管理" })).toBeTruthy());
    expect(screen.queryByRole("link", { name: "秘密" })).toBeNull();
  });
});
