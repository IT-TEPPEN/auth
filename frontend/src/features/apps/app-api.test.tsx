import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import { renderApp } from "@/test/render";

const section = () => screen.findByRole("region", { name: "API" });

// The API of an app (ADR-025, ADR-026 §1・§6): the owners make it and change its scopes; the server
// issues the identifier.
describe("the API of an app", () => {
  it("makes the API with its scopes, showing a refused scope name under it", async () => {
    const user = userEvent.setup();
    renderApp("/apps/app-mockMon01", "admin");

    await user.click(await within(await section()).findByRole("button", { name: "API を作る" }));
    const form = screen.getByRole("form", { name: "API の作成" });
    expect((within(form).getByLabelText(/^名前/) as HTMLInputElement).value).toBe("監視");
    await user.click(within(form).getByRole("button", { name: "スコープを足す" }));
    await user.type(within(form).getByLabelText("スコープ 1 の名前"), "Alerts:read");
    await user.click(within(form).getByRole("button", { name: "作成する" }));

    expect(await within(form).findByText("英小文字で始め、英小文字・数字・_ . - : だけにしてください。")).toBeTruthy();
    expect(within(form).queryByRole("alert")).toBeNull();

    await user.clear(within(form).getByLabelText("スコープ 1 の名前"));
    await user.type(within(form).getByLabelText("スコープ 1 の名前"), "alerts:read");
    await user.type(within(form).getByLabelText("スコープ 1 の説明"), "警報を読む");
    await user.click(within(form).getByRole("button", { name: "作成する" }));

    const made = await section();
    expect(await within(made).findByText(/^https:\/\/auth\.example\.com\/apis\/api-mock\d+$/)).toBeTruthy();
    expect(within(within(made).getByRole("table", { name: "スコープ" })).getByText("alerts:read")).toBeTruthy();
    expect(within(made).queryByRole("button", { name: "API を作る" })).toBeNull();
  });

  it("replaces the scopes, keeping the identifier", async () => {
    const user = userEvent.setup();
    const { api } = renderApp("/apps/app-a1b2c3d4", "user");

    await user.click(await within(await section()).findByRole("button", { name: "API を変える" }));
    const form = screen.getByRole("form", { name: "API の変更" });
    await user.click(within(form).getByRole("button", { name: "スコープ 2 を消す" }));
    await user.click(within(form).getByRole("button", { name: "保存する" }));

    const scopes = await within(await section()).findByRole("table", { name: "スコープ" });
    expect(within(scopes).queryByText("pages:write")).toBeNull();
    expect(within(await section()).getByText("https://auth.example.com/apis/api-a1b2c3d4")).toBeTruthy();
    const saved = (api.handle("GET", "/api/v3/apis").body as { items: { id: string; scopes: { name: string }[]; version: number }[] }).items
      .find((a) => a.id === "api-a1b2c3d4")!;
    expect(saved.scopes.map((s) => s.name)).toEqual(["pages:read"]);
    expect(saved.version).toBe(2);
  });
});
