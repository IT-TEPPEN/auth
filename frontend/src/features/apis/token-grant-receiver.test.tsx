import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import { renderApp } from "@/test/render";

const path = "/apps/app-a1b2c3d4/api";
const section = () => screen.findByRole("region", { name: "一時トークンの受け手" });
const on = { secretsEnabled: true, tokenGrantsEnabled: true };

// An administrator approves an API as a receiver of token grants (ADR-010 §1.3).
describe("the receiver of token grants", () => {
  it("approves with the types, showing a refused type, and withdraws", async () => {
    const user = userEvent.setup();
    renderApp(path, "admin", on);

    await user.click(within(await section()).getByRole("button", { name: "受け手として承認する" }));
    const dialog = await screen.findByRole("dialog", { name: "「社内 Wiki」を受け手として承認しますか" });
    const types = within(dialog).getByLabelText(/受け付ける操作の種類/);
    await user.type(types, "Wiki");
    await user.click(within(dialog).getByRole("button", { name: "承認する" }));
    expect((await within(dialog).findByRole("alert")).textContent).toContain("英小文字で始め");

    await user.clear(types);
    await user.type(types, "wiki_pages\nwiki_search");
    await user.click(within(dialog).getByRole("button", { name: "承認する" }));
    expect(await within(await section()).findByText("wiki_pages、wiki_search")).toBeTruthy();
    expect(within(await section()).getByText(/承認した人：/)).toBeTruthy();

    await user.click(within(await section()).getByRole("button", { name: "承認を外す" }));
    await user.click(within(await screen.findByRole("dialog")).getByRole("button", { name: "承認を外す" }));
    expect(await within(await section()).findByText(/承認されていません/)).toBeTruthy();
  });

  it("only tells an owner whom to ask", async () => {
    renderApp(path, "user", on);
    expect(within(await section()).getByText(/管理者に承認を頼んでください/)).toBeTruthy();
    expect(within(await section()).queryByRole("button")).toBeNull();
  });

  it("shows nothing while the server does not serve token grants", async () => {
    renderApp(path, "admin");
    expect(await screen.findByText("https://auth.example.com/apis/api-a1b2c3d4")).toBeTruthy();
    expect(screen.queryByRole("region", { name: "一時トークンの受け手" })).toBeNull();
  });
});
