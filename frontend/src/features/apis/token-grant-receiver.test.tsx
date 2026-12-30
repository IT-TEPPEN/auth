import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import { renderApp } from "@/test/render";

const path = "/apps/app-a1b2c3d4/api";
const section = () => screen.findByRole("region", { name: "一時トークンの受け取り" });
const on = { secretsEnabled: true, tokenGrantsEnabled: true };

// An administrator approves an API as a receiver of token grants (ADR-010 §1.3).
describe("the receiver of token grants", () => {
  it("approves with the types, showing a refused type, and withdraws", async () => {
    const user = userEvent.setup();
    renderApp(path, "admin", on);

    await user.click(within(await section()).getByRole("button", { name: "受け取りを認める" }));
    const dialog = await screen.findByRole("dialog", { name: "「社内 Wiki」に一時トークンの受け取りを認めますか" });
    expect(within(dialog).getByText(/どの操作を許すかは、ここでは決めません/)).toBeTruthy();
    const name = within(dialog).getByLabelText("名前 1");
    await user.type(name, "Wiki");
    await user.click(within(dialog).getByRole("button", { name: "認める" }));
    expect((await within(dialog).findByRole("alert")).textContent).toContain("英小文字で始め");

    await user.clear(name);
    await user.type(name, "wiki_pages");
    expect(within(dialog).getByText('"type": "wiki_pages"')).toBeTruthy();
    await user.click(within(dialog).getByRole("button", { name: "別の書き方の名前も足す" }));
    await user.type(within(dialog).getByLabelText("名前 2"), "wiki_search");
    await user.click(within(dialog).getByRole("button", { name: "認める" }));
    expect(await within(await section()).findByText("wiki_pages、wiki_search")).toBeTruthy();
    expect(within(await section()).getByText(/認めた人：/)).toBeTruthy();

    await user.click(within(await section()).getByRole("button", { name: "受け取りを止める" }));
    await user.click(within(await screen.findByRole("dialog")).getByRole("button", { name: "受け取りを止める" }));
    expect(await within(await section()).findByText(/まだ受け取れません/)).toBeTruthy();
  });

  it("only tells an owner whom to ask", async () => {
    renderApp(path, "user", on);
    expect(within(await section()).getByText(/管理者に頼んで認めてもらってください/)).toBeTruthy();
    expect(within(await section()).queryByRole("button")).toBeNull();
  });

  it("shows nothing while the server does not serve token grants", async () => {
    renderApp(path, "admin");
    expect(await screen.findByText("https://auth.example.com/apis/api-a1b2c3d4")).toBeTruthy();
    expect(screen.queryByRole("region", { name: "一時トークンの受け取り" })).toBeNull();
  });
});
