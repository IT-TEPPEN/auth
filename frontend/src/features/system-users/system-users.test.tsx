import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { renderApp } from "@/test/render";

const section = () => screen.findByRole("region", { name: "システムユーザー" });
const list = async () => within(await section()).findByRole("list", { name: "システムユーザー" });
const item = async (name: string) => within(await list()).getByRole("listitem", { name });

// The system users on the app screen (ADR-026 §8). The API decides; these check that the screen
// offers what it allows and shows what it refuses.
describe("system users of an app", () => {
  beforeEach(() => vi.spyOn(window, "confirm").mockReturnValue(true));
  afterEach(() => vi.restoreAllMocks());

  it("lets an owner of an approved app create one, with them as its manager", async () => {
    const user = userEvent.setup();
    renderApp("/apps/app-mockExp01", "user");

    expect(await item("report-job")).toBeTruthy();
    const form = await within(await section()).findByRole("form", { name: "システムユーザーを作る" });
    await user.type(within(form).getByLabelText("新しいシステムユーザーの名前"), "nightly");
    await user.click(within(form).getByRole("button", { name: "作る" }));

    const created = await waitFor(() => item("nightly"));
    expect(within(created).getByText("管理者：山田 太郎（yamada@example.com）・作成者")).toBeTruthy();
    expect((within(form).getByLabelText("新しいシステムユーザーの名前") as HTMLInputElement).value).toBe("");
  });

  it("shows why a name is refused", async () => {
    const user = userEvent.setup();
    renderApp("/apps/app-mockExp01", "user");

    const form = await within(await section()).findByRole("form", { name: "システムユーザーを作る" });
    await user.type(within(form).getByLabelText("新しいシステムユーザーの名前"), "report-job");
    await user.click(within(form).getByRole("button", { name: "作る" }));

    expect((await within(form).findByRole("alert")).textContent).toBe("[USY005] アプリに同じ名前のシステムユーザーがあります。");
  });

  it("offers no system users to an app that is not approved", async () => {
    renderApp("/apps/app-a1b2c3d4", "user");

    expect(await within(await section()).findByText(/承認されていないアプリは、システムユーザーを持てません/)).toBeTruthy();
    expect(within(await section()).queryByRole("form")).toBeNull();
  });

  it("lets an admin change system users but not create them in an app they do not own", async () => {
    renderApp("/apps/app-mockExp01", "admin");

    const report = await item("report-job");
    expect(within(report).getByRole("button", { name: "止める" })).toBeTruthy();
    expect(within(await section()).queryByRole("form", { name: "システムユーザーを作る" })).toBeNull();
    expect(within(await section()).getByText("システムユーザーを作れるのは、アプリの持ち主だけです。")).toBeTruthy();
  });

  it("renames, stops, starts and deletes a system user", async () => {
    const user = userEvent.setup();
    renderApp("/apps/app-mockExp01", "user");

    await user.click(within(await item("report-job")).getByRole("button", { name: "名前を変える" }));
    const rename = within(await section()).getByRole("form", { name: "report-job の名前を変える" });
    await user.clear(within(rename).getByLabelText("名前"));
    await user.type(within(rename).getByLabelText("名前"), "monthly-report");
    await user.click(within(rename).getByRole("button", { name: "保存する" }));

    const renamed = await waitFor(() => item("monthly-report"));
    await user.click(within(renamed).getByRole("button", { name: "止める" }));
    expect(await within(await item("monthly-report")).findByText("止めている")).toBeTruthy();
    await user.click(within(await item("monthly-report")).getByRole("button", { name: "動かす" }));
    await waitFor(async () => expect(within(await item("monthly-report")).queryByText("止めている")).toBeNull());

    await user.click(within(await item("monthly-report")).getByRole("button", { name: "消す" }));
    await waitFor(async () => expect(within(await list()).queryByRole("listitem", { name: "monthly-report" })).toBeNull());
  });

  it("does not overwrite a change made since the name was opened", async () => {
    const user = userEvent.setup();
    const { api } = renderApp("/apps/app-mockExp01", "user");

    await user.click(within(await item("report-job")).getByRole("button", { name: "名前を変える" }));
    api.handle("PATCH", "/api/v3/system-users/sysuser-1m0TLAji", { version: 1, is_active: false });
    // Another change on the screen reads the lists again, so the form's system user is the changed one.
    await user.click(within(await item("batch-server")).getByRole("button", { name: "止める" }));
    expect(await within(await item("batch-server")).findByText("止めている")).toBeTruthy();
    const rename = within(await section()).getByRole("form", { name: "report-job の名前を変える" });
    await user.type(within(rename).getByLabelText("名前"), "-2");
    await user.click(within(rename).getByRole("button", { name: "保存する" }));

    expect((await within(rename).findByRole("alert")).textContent).toContain("[USY008]");
  });

  it("adds a manager and refuses to remove the last one", async () => {
    const user = userEvent.setup();
    renderApp("/apps/app-mockExp01", "user");

    const report = await item("report-job");
    await user.click(within(report).getByRole("button", { name: "抜ける" }));
    expect((await within(report).findByRole("alert")).textContent).toBe(
      "[USY011] 最後の管理者は外せません。先にほかの人を管理者にしてください。",
    );

    await user.selectOptions(within(report).getByLabelText("report-job の管理者に足すユーザー"), "3");
    await user.click(within(report).getByRole("button", { name: "管理者に足す" }));
    const managers = await within(await item("report-job")).findByRole("list", { name: "report-job の管理者" });
    await waitFor(() => expect(within(managers).getByText("管理者：佐藤 花子（sato@example.com）")).toBeTruthy());
  });
});
