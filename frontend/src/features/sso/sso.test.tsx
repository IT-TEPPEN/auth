import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { renderApp } from "@/test/render";

const settings = () => screen.findByRole("region", { name: "SSO の設定" });
const menu = () => screen.findByRole("navigation", { name: "アプリのメニュー" });

// The SSO settings of an app (ADR-010 §1.1): the owners set them up with no approval, and issue the
// client_secrets of a confidential app, whose value is shown once.
describe("the SSO settings of an app", () => {
  it("sets them up, showing a refused URL under its list", async () => {
    const user = userEvent.setup();
    renderApp("/apps/app-mockExp01/sso", "user");

    await user.click(await within(await settings()).findByRole("button", { name: "SSO を設定する" }));
    const form = screen.getByRole("form", { name: "SSO の設定の作成" });
    await user.type(within(form).getByLabelText(/^サインインの戻り先/), "https://expense.example/cb{enter}expense.example/cb");
    await user.click(within(form).getByRole("button", { name: "作成する" }));
    expect(await within(form).findByText("expense.example/cb: https:// か http:// で始まる URL にしてください。# は付けません。")).toBeTruthy();

    await user.clear(within(form).getByLabelText(/^サインインの戻り先/));
    await user.type(within(form).getByLabelText(/^サインインの戻り先/), "https://expense.example/cb");
    await user.type(within(form).getByLabelText(/^サインアウトの戻り先/), "https://expense.example/");
    await user.click(within(form).getByRole("button", { name: "作成する" }));

    const made = await settings();
    expect(await within(made).findByText("app-mockExp01")).toBeTruthy();
    expect(within(made).getByText("https://expense.example/cb")).toBeTruthy();
    expect(within(made).getByText("https://expense.example/")).toBeTruthy();
    expect(await screen.findByRole("region", { name: "client_secret" })).toBeTruthy();
  });

  it("issues a client_secret, shown once, and turns one off", async () => {
    const user = userEvent.setup();
    renderApp("/apps/app-a1b2c3d4/sso", "user");

    const secrets = await screen.findByRole("region", { name: "client_secret" });
    await user.click(within(secrets).getByRole("button", { name: "client_secret を発行する" }));
    const form = within(secrets).getByRole("form", { name: "client_secret の発行" });
    await user.type(within(form).getByLabelText(/^名前/), "検証");
    await user.click(within(form).getByRole("button", { name: "発行する" }));

    const issued = await within(secrets).findByRole("status", { name: "発行した client_secret" });
    expect(within(issued).getByText(/^auth_cs_/)).toBeTruthy();
    const table = within(secrets).getByRole("table", { name: "client_secret" });
    expect(await within(table).findByRole("row", { name: /^検証 有効/ })).toBeTruthy();
    await user.click(within(issued).getByRole("button", { name: "閉じる" }));
    expect(within(secrets).queryByText(/^auth_cs_/)).toBeNull();

    await user.click(within(table).getByRole("button", { name: "「本番」を無効にする" }));
    expect(await within(table).findByRole("button", { name: "「本番」を有効に戻す" })).toBeTruthy();
    expect(within(table).getByRole("row", { name: /^本番 無効/ })).toBeTruthy();

    vi.spyOn(window, "confirm").mockReturnValue(true);
    await user.click(within(table).getByRole("button", { name: "「本番」を消す" }));
    await vi.waitFor(() => expect(within(table).queryByRole("row", { name: /^本番/ })).toBeNull());
  });

  it("warns that public drops the client_secrets, and needs https", async () => {
    const user = userEvent.setup();
    renderApp("/apps/app-a1b2c3d4/sso", "user");

    await user.click(await within(await settings()).findByRole("button", { name: "SSO の設定を変える" }));
    const form = screen.getByRole("form", { name: "SSO の設定の変更" });
    await user.click(within(form).getByLabelText(/^public/));
    expect(within(form).getByText("public に変えると、client_secret はすべて消えます。")).toBeTruthy();
    await user.type(within(form).getByLabelText(/^サインアウトの戻り先/), "http://wiki.example.com/");
    await user.click(within(form).getByRole("button", { name: "保存する" }));
    expect(await within(form).findByRole("alert")).toHaveProperty("textContent", "[UCS005] public のアプリの戻り先は https にしてください。");

    await user.clear(within(form).getByLabelText(/^サインアウトの戻り先/));
    await user.click(within(form).getByRole("button", { name: "保存する" }));
    expect(await within(await settings()).findByText(/^public（/)).toBeTruthy();
    expect(screen.queryByRole("region", { name: "client_secret" })).toBeNull();
  });

  it("is a step of the overview, and is not there while the server serves no SSO", async () => {
    const view = renderApp("/apps/app-mockExp01", "user");
    const prepare = await screen.findByRole("region", { name: "使い方ごとの準備" });
    expect(await within(prepare).findByText("認証アプリで人をサインインさせる（SSO）")).toBeTruthy();
    expect(within(prepare).getByRole("link", { name: "SSO を設定する" })).toBeTruthy();
    expect(within(await menu()).getByRole("link", { name: "SSO" })).toBeTruthy();
    view.unmount();

    renderApp("/apps/app-mockExp01", "user", { secretsEnabled: true, oidcEnabled: false });
    const off = await screen.findByRole("region", { name: "使い方ごとの準備" });
    expect(await within(off).findByText(/人がいないところで動く/)).toBeTruthy();
    expect(within(off).queryByText("認証アプリで人をサインインさせる（SSO）")).toBeNull();
    expect(within(await menu()).queryByRole("link", { name: "SSO" })).toBeNull();
  });
});
