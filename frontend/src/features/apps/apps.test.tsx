import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { renderApp } from "@/test/render";

const list = () => screen.findByRole("list", { name: "アプリ一覧" });
const owners = () => screen.findByRole("list", { name: "持ち主" });
const ownerRow = async (name: string) =>
  within(await owners())
    .getByText(new RegExp(name))
    .closest("li")!;
const section = (name: string) => screen.getByRole("region", { name });
const openApiTab = async (user: ReturnType<typeof userEvent.setup>) => {
  await user.click(within(screen.getByRole("navigation", { name: "アプリのメニュー" })).getByRole("link", { name: /^公開する API/ }));
  return screen.findByRole("region", { name: "API" });
};

// The apps screen for their owners (ADR-026 §1). The API decides; these check that the screen offers
// what it allows and shows what it refuses.
describe("apps screen", () => {
  beforeEach(() => vi.spyOn(window, "confirm").mockReturnValue(true));
  afterEach(() => vi.restoreAllMocks());

  it("lists only the apps the user owns, marking those with an API", async () => {
    renderApp("/apps", "user");

    const item = within(await list()).getByRole("link", { name: /社内 Wiki/ });
    expect(within(item).getByText("API")).toBeTruthy();
    expect(within(item).getByText("持ち主 2 人")).toBeTruthy();
    expect(screen.queryByText("監視")).toBeNull();
  });

  it("lists every app to an admin", async () => {
    renderApp("/apps", "admin");

    const item = within(await list()).getByRole("link", { name: /監視/ });
    expect(within(item).queryByText("API")).toBeNull();
  });

  it("offers apps in the account menu", async () => {
    renderApp("/", "user");
    expect(await screen.findByRole("link", { name: "アプリ" })).toBeTruthy();
  });

  it("opens an app beside the list, with its owners and its API", async () => {
    const user = userEvent.setup();
    renderApp("/apps", "user");

    await user.click(within(await list()).getByRole("link", { name: /社内 Wiki/ }));

    expect(await ownerRow("山田 太郎")).toBeTruthy();
    expect(await ownerRow("佐藤 花子")).toBeTruthy();
    const api = await openApiTab(user);
    expect(await within(api).findByText("https://auth.example.com/apis/api-a1b2c3d4")).toBeTruthy();
    const scopes = within(api).getByRole("table", { name: "スコープ" });
    expect(within(scopes).getByText("pages:write")).toBeTruthy();
    expect(
      within(await list())
        .getByRole("link", { name: /社内 Wiki/ })
        .getAttribute("aria-current"),
    ).toBe("page");
  });

  it("says why an app the user does not own is not shown", async () => {
    renderApp("/apps/app-mockMon01", "user");

    expect((await screen.findByRole("alert")).textContent).toBe("[UCA002] このアプリを見る権限がありません。");
  });

  it("creates an app with the creator as its owner and opens it", async () => {
    const { router } = renderApp("/apps", "user");
    const user = userEvent.setup();
    await list();

    await user.click(screen.getByRole("button", { name: "アプリを作る" }));
    const form = screen.getByRole("form", { name: "アプリの作成" });
    await user.click(within(form).getByRole("button", { name: "作成する" }));
    expect(await within(form).findByText("入力してください。")).toBeTruthy();

    await user.type(within(form).getByLabelText(/^名前/), "経費");
    await user.click(within(form).getByRole("button", { name: "作成する" }));

    expect(await screen.findByRole("heading", { name: "経費" })).toBeTruthy();
    expect(router.state.location.pathname).toMatch(/^\/apps\/app-/);
    expect(await ownerRow("山田 太郎")).toBeTruthy();
    expect(await within(await openApiTab(user)).findByText(/API はまだありません/)).toBeTruthy();
  });

  it("shows and changes the URL, and takes it away", async () => {
    const user = userEvent.setup();
    const { api } = renderApp("/apps/app-a1b2c3d4", "user");
    expect((await screen.findByRole("link", { name: "https://wiki.example.com" })).getAttribute("href")).toBe("https://wiki.example.com");

    const save = async (url: string) => {
      await user.click(await screen.findByRole("button", { name: "名前・説明・URL を変える" }));
      const form = screen.getByRole("form", { name: "アプリの変更" });
      await user.clear(within(form).getByLabelText(/^アプリの URL/));
      if (url) await user.type(within(form).getByLabelText(/^アプリの URL/), url);
      await user.click(within(form).getByRole("button", { name: "保存する" }));
      return form;
    };
    const form = await save("http://wiki.example.com");
    expect(await within(form).findByText(/^https:\/\/ で始まる URL にしてください/)).toBeTruthy();
    await user.click(within(form).getByRole("button", { name: "やめる" }));

    await save("https://wiki2.example.com/");
    expect(await screen.findByRole("link", { name: "https://wiki2.example.com" })).toBeTruthy();
    await save("");
    await waitFor(() => expect(screen.queryByRole("link", { name: "https://wiki2.example.com" })).toBeNull());
    expect((api.handle("GET", "/api/v3/apps/app-a1b2c3d4").body as { url: string }).url).toBe("");
  });

  it("changes the name and the description", async () => {
    const user = userEvent.setup();
    renderApp("/apps/app-a1b2c3d4", "user");
    await owners();

    await user.click(screen.getByRole("button", { name: "名前・説明・URL を変える" }));
    const form = screen.getByRole("form", { name: "アプリの変更" });
    await user.clear(within(form).getByLabelText(/^名前/));
    await user.type(within(form).getByLabelText(/^名前/), "全社 Wiki");
    await user.click(within(form).getByRole("button", { name: "保存する" }));

    expect(await screen.findByRole("heading", { name: "全社 Wiki" })).toBeTruthy();
    expect(within(await list()).getByRole("link", { name: /全社 Wiki/ })).toBeTruthy();
  });

  it("lets an owner add an owner and take them out again", async () => {
    const user = userEvent.setup();
    const { api } = renderApp("/apps/app-a1b2c3d4", "user");
    await owners();

    const candidates = within(screen.getByLabelText("持ち主に足すユーザー"))
      .getAllByRole("option")
      .map((o) => o.textContent);
    expect(candidates).toEqual(["ユーザーを選ぶ", "鈴木 一郎（suzuki@example.com）"]);

    await user.selectOptions(screen.getByLabelText("持ち主に足すユーザー"), "4");
    await user.click(screen.getByRole("button", { name: "持ち主に足す" }));
    await user.click(within(await ownerRow("鈴木 一郎")).getByRole("button", { name: "外す" }));

    await waitFor(async () => expect(within(await owners()).queryByText(/鈴木 一郎/)).toBeNull());
    expect((api.handle("GET", "/api/v3/apps/app-a1b2c3d4").body as { owners: number[] }).owners).toEqual([2, 3]);
  });

  it("goes back to the list after leaving an app", async () => {
    const user = userEvent.setup();
    const { router } = renderApp("/apps/app-a1b2c3d4", "user");

    await user.click(within(await ownerRow("山田 太郎")).getByRole("button", { name: "抜ける" }));

    await waitFor(() => expect(router.state.location.pathname).toBe("/apps"));
    expect(within(await list()).getByRole("link", { name: /経費精算/ })).toBeTruthy();
    expect(within(await list()).queryByRole("link", { name: /社内 Wiki/ })).toBeNull();
  });

  it("keeps an admin on the app after leaving it, as admins see every app", async () => {
    const user = userEvent.setup();
    const { router } = renderApp("/apps?action=create", "admin");

    const form = await screen.findByRole("form", { name: "アプリの作成" });
    await user.type(within(form).getByLabelText(/^名前/), "経費");
    await user.click(within(form).getByRole("button", { name: "作成する" }));
    await user.selectOptions(await screen.findByLabelText("持ち主に足すユーザー"), "4");
    await user.click(screen.getByRole("button", { name: "持ち主に足す" }));
    await ownerRow("鈴木 一郎");
    const path = router.state.location.pathname;
    await user.click(within(await owners()).getByRole("button", { name: "抜ける" }));

    await waitFor(async () => expect(within(await owners()).getAllByRole("listitem")).toHaveLength(1));
    expect(router.state.location.pathname).toBe(path);
  });

  it("shows why the last owner cannot leave", async () => {
    const user = userEvent.setup();
    renderApp("/apps/app-mockMon01", "admin");

    await user.click(within(await ownerRow("鈴木 一郎")).getByRole("button", { name: "外す" }));

    expect((await within(section("持ち主")).findByRole("alert")).textContent).toBe(
      "[UCA007] 最後の持ち主は外せません。先にほかの人を持ち主にしてください。",
    );
  });
});
