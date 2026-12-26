import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { renderApp } from "@/test/render";

type TUser = ReturnType<typeof userEvent.setup>;

const section = () => screen.findByRole("region", { name: "システムユーザー" });
const table = async () => within(await section()).findByRole("table", { name: "システムユーザー" });
const createButton = async () => within(await section()).findByRole("button", { name: "システムユーザーを作る" });
const open = async (user: TUser, name: string) => {
  await user.click(await within(await table()).findByRole("link", { name }));
  return screen.findByRole("heading", { name });
};
const managers = (name: string) => screen.findByRole("list", { name: `${name} の管理者` });

// The system users of an app (ADR-026 §8): a list on the app's tab, each one on its own screen. The API
// decides; these check that the screens offer what it allows and show what it refuses.
describe("system users of an app", () => {
  beforeEach(() => vi.spyOn(window, "confirm").mockReturnValue(true));
  afterEach(() => vi.restoreAllMocks());

  it("lets an owner of an approved app create one, with them as its manager, and opens it", async () => {
    const user = userEvent.setup();
    const { router } = renderApp("/apps/app-mockExp01/system-users", "user");

    expect(await within(await table()).findByRole("link", { name: "report-job" })).toBeTruthy();
    await user.click(await createButton());
    const dialog = await screen.findByRole("dialog", { name: "システムユーザーを作る" });
    await user.type(within(dialog).getByLabelText("名前"), "nightly");
    await user.click(within(dialog).getByRole("button", { name: "作る" }));

    expect(await screen.findByRole("heading", { name: "nightly" })).toBeTruthy();
    expect(router.state.location.pathname).toMatch(/^\/apps\/app-mockExp01\/system-users\/sysuser-/);
    expect(within(await managers("nightly")).getByText(/山田 太郎/).textContent).toContain("作った人");
  });

  it("shows why a name is refused, in the dialog", async () => {
    const user = userEvent.setup();
    renderApp("/apps/app-mockExp01/system-users", "user");

    await user.click(await createButton());
    const dialog = await screen.findByRole("dialog", { name: "システムユーザーを作る" });
    await user.type(within(dialog).getByLabelText("名前"), "report-job");
    await user.click(within(dialog).getByRole("button", { name: "作る" }));

    expect((await within(dialog).findByRole("alert")).textContent).toBe("[USY005] アプリに同じ名前のシステムユーザーがあります。");
  });

  it("says why no system user is made in an app that is not approved", async () => {
    renderApp("/apps/app-a1b2c3d4/system-users", "user");

    expect(await createButton()).toHaveProperty("disabled", true);
    expect(within(await section()).getByText("アプリが承認されると作れます。")).toBeTruthy();
  });

  it("lets an admin change system users but not create them in an app they do not own", async () => {
    const user = userEvent.setup();
    renderApp("/apps/app-mockExp01/system-users", "admin");

    expect(await createButton()).toHaveProperty("disabled", true);
    expect(within(await section()).getByText("作れるのは、アプリの持ち主だけです。")).toBeTruthy();
    await open(user, "report-job");
    expect(await screen.findByRole("button", { name: "止める" })).toBeTruthy();
  });

  it("renames, stops, starts and deletes a system user", async () => {
    const user = userEvent.setup();
    const { router } = renderApp("/apps/app-mockExp01/system-users", "user");

    await open(user, "report-job");
    await user.click(await screen.findByRole("button", { name: "名前を変える" }));
    const rename = await screen.findByRole("form", { name: "report-job の名前を変える" });
    await user.clear(within(rename).getByLabelText("名前"));
    await user.type(within(rename).getByLabelText("名前"), "monthly-report");
    await user.click(within(rename).getByRole("button", { name: "保存する" }));

    expect(await screen.findByRole("heading", { name: "monthly-report" })).toBeTruthy();
    await waitFor(() => expect(screen.queryByRole("dialog", { name: "名前を変える" })).toBeNull());
    await user.click(screen.getByRole("button", { name: "止める" }));
    expect(await screen.findByText("止めている")).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "動かす" }));
    expect(await screen.findByText("動いている")).toBeTruthy();

    await user.click(within(screen.getByRole("region", { name: "消す" })).getByRole("button", { name: "消す" }));
    await waitFor(() => expect(router.state.location.pathname).toBe("/apps/app-mockExp01/system-users"));
    await waitFor(async () => expect(within(await table()).queryByRole("link", { name: "monthly-report" })).toBeNull());
  });

  it("does not overwrite a change made since the name was opened", async () => {
    const user = userEvent.setup();
    const { api } = renderApp("/apps/app-mockExp01/system-users", "user");

    await open(user, "report-job");
    await user.click(await screen.findByRole("button", { name: "名前を変える" }));
    api.handle("PATCH", "/api/v3/system-users/sysuser-1m0TLAji", { version: 1, is_active: false });
    // Another change on the screen reads the system user again, so the screen shows the changed one.
    await user.selectOptions(screen.getByLabelText("report-job の管理者に足すユーザー"), "3");
    await user.click(screen.getByRole("button", { name: "足す" }));
    expect(await screen.findByText("止めている")).toBeTruthy();
    const rename = screen.getByRole("form", { name: "report-job の名前を変える" });
    await user.type(within(rename).getByLabelText("名前"), "-2");
    await user.click(within(rename).getByRole("button", { name: "保存する" }));

    expect((await within(rename).findByRole("alert")).textContent).toContain("[USY008]");
  });

  it("adds a manager and refuses to remove the last one", async () => {
    const user = userEvent.setup();
    renderApp("/apps/app-mockExp01/system-users", "user");

    await open(user, "report-job");
    await user.click(within(await managers("report-job")).getByRole("button", { name: "抜ける" }));
    expect((await screen.findByRole("alert")).textContent).toBe("[USY011] 最後の管理者は外せません。先にほかの人を管理者にしてください。");

    await user.selectOptions(screen.getByLabelText("report-job の管理者に足すユーザー"), "3");
    await user.click(screen.getByRole("button", { name: "足す" }));
    await waitFor(async () => expect(within(await managers("report-job")).getByText(/佐藤 花子/)).toBeTruthy());
  });

  it("shows the scopes given, which of them the app may not use, and replaces them", async () => {
    const user = userEvent.setup();
    const { api } = renderApp("/apps/app-mockExp01/system-users", "user");

    const listed = within(await table())
      .getByRole("link", { name: "report-job" })
      .closest("tr")!;
    expect(listed.textContent).toContain("3 個（1 個止まっている）");
    await open(user, "report-job");
    const scopes = screen.getByRole("table", { name: "report-job のスコープ" });
    expect(within(scopes).getByRole("row", { name: "社内 Wiki pages:write 止まっている（アプリへの許可がない）" })).toBeTruthy();
    expect(within(scopes).getByRole("row", { name: "認証アプリ users:read 使える" })).toBeTruthy();

    await user.click(screen.getByRole("button", { name: "スコープを選ぶ" }));
    const form = await screen.findByRole("form", { name: "report-job のスコープを選ぶ" });
    const wiki = await within(form).findByRole("group", { name: "社内 Wiki" });
    expect(within(wiki).getByRole("checkbox", { name: /^pages:write.*アプリへの許可がない$/ })).toHaveProperty("checked", true);
    await user.click(within(wiki).getByRole("checkbox", { name: /^pages:read/ }));
    await user.click(
      within(within(form).getByRole("group", { name: "認証アプリ" })).getByRole("checkbox", { name: /^organizations:read/ }),
    );
    await user.click(within(form).getByRole("button", { name: "保存する" }));

    await waitFor(() => expect(screen.queryByRole("form", { name: "report-job のスコープを選ぶ" })).toBeNull());
    const saved = (api.handle("GET", "/api/v3/system-users/sysuser-1m0TLAji").body as { scopes: { scope: string }[] }).scopes;
    expect(saved.map((x) => x.scope).sort()).toEqual(["pages:read", "pages:write", "users:read"]);
    expect(
      within(screen.getByRole("table", { name: "report-job のスコープ" })).getByRole("row", { name: "社内 Wiki pages:read 使える" }),
    ).toBeTruthy();
  });

  it("says a new system user has no scopes, and refuses one the app may not use", async () => {
    const user = userEvent.setup();
    const { api } = renderApp("/apps/app-mockExp01/system-users", "user");

    await user.click(await createButton());
    const dialog = await screen.findByRole("dialog", { name: "システムユーザーを作る" });
    await user.type(within(dialog).getByLabelText("名前"), "nightly");
    await user.click(within(dialog).getByRole("button", { name: "作る" }));
    expect(await screen.findByText("割り当てたスコープはありません。トークンを取っても、何も呼べません。")).toBeTruthy();

    await user.click(screen.getByRole("button", { name: "スコープを選ぶ" }));
    const form = await screen.findByRole("form", { name: "nightly のスコープを選ぶ" });
    await user.click(await within(form).findByRole("checkbox", { name: /^pages:read/ }));
    api.handle("DELETE", "/api/v3/grants/grant-mockG103");
    await user.click(within(form).getByRole("button", { name: "保存する" }));
    expect((await within(form).findByRole("alert")).textContent).toContain("[USY013]");
  });
});

// The way in for a manager who does not own the app, and so cannot open the app's screen.
describe("my system users", () => {
  it("lists the system users the user manages, with their apps, and opens one", async () => {
    const user = userEvent.setup();
    renderApp("/system-users", "user");

    const mine = await screen.findByRole("table", { name: "自分のシステムユーザー" });
    expect(within(mine).getAllByRole("row")).toHaveLength(4);
    expect(within(mine).queryByRole("link", { name: "metrics-agent" })).toBeNull();
    const relay = within(mine).getByRole("link", { name: "alert-relay" }).closest("tr")!;
    expect(relay.textContent).toContain("監視");
    expect(relay.textContent).toContain("止めている");

    await user.click(within(mine).getByRole("link", { name: "alert-relay" }));
    expect(await screen.findByRole("heading", { name: "alert-relay" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "動かす" })).toBeTruthy();
    expect(screen.getByRole("link", { name: "← 自分のシステムユーザー" })).toBeTruthy();
  });
});
