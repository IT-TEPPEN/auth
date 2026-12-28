import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import { renderApp } from "@/test/render";

const notice = () => screen.findByRole("region", { name: "停止中" });

// An administrator stops an app and resumes it (ADR-026 §4).
describe("stopping an app", () => {
  it("stops the app once confirmed, and resumes it", async () => {
    const user = userEvent.setup();
    const { api } = renderApp("/apps/app-mockMon01", "admin");
    const stopped = () => (api.handle("GET", "/api/v3/apps/app-mockMon01").body as { stopped: object | null }).stopped;

    await user.click(await screen.findByRole("button", { name: "アプリを止める" }));
    const dialog = await screen.findByRole("dialog", { name: "「監視」を止めますか" });
    expect(within(dialog).getByText(/ほかのアプリの API では、最長 1 時間/)).toBeTruthy();
    expect(stopped()).toBeNull();
    await user.click(within(dialog).getByRole("button", { name: "アプリを止める" }));

    expect(await within(await notice()).findByText(/止めた人：/)).toBeTruthy();
    expect(stopped()).not.toBeNull();
    expect(screen.queryByRole("button", { name: "アプリを止める" })).toBeNull();

    await user.click(within(await notice()).getByRole("button", { name: "再開する" }));
    await user.click(within(await screen.findByRole("dialog")).getByRole("button", { name: "再開する" }));
    expect(await screen.findByRole("button", { name: "アプリを止める" })).toBeTruthy();
    expect(stopped()).toBeNull();
  });

  it("only tells an owner that the app is stopped", async () => {
    const { api, router } = renderApp("/apps", "user");
    api.role = "admin";
    api.handle("POST", "/api/v3/apps/app-mockExp01/stop");
    api.role = "user";
    await router.navigate("/apps/app-mockExp01");

    expect(within(await notice()).getByText(/管理者に連絡してください/)).toBeTruthy();
    expect(within(await notice()).queryByRole("button")).toBeNull();
    expect(screen.queryByRole("button", { name: "アプリを止める" })).toBeNull();
  });
});
