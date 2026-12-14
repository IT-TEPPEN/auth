import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import { renderApp } from "@/test/render";

const dialog = () => screen.getByRole("dialog", { name: "API を登録" });

// The admin screen of the APIs that tokens are issued for (ADR-025).
describe("API screen", () => {
  it("lists the APIs with their scopes and marks the auth app's own", async () => {
    renderApp("/admin/apis", "admin");

    expect(await screen.findByText("認証アプリ（認証アプリ自身）")).toBeTruthy();
    expect(screen.getByText("https://wiki.example.com/api")).toBeTruthy();
    expect(screen.getByText("pages:read pages:write")).toBeTruthy();
  });

  it("registers an API with scopes and lists it", async () => {
    const { api } = renderApp("/admin/apis", "admin");
    const user = userEvent.setup();
    await screen.findByText("社内 Wiki");

    await user.click(screen.getByRole("button", { name: "API を登録" }));
    await user.type(within(dialog()).getByLabelText(/^識別子/), "https://chat.example.com/api");
    await user.type(within(dialog()).getByLabelText("名前"), "チャット");
    await user.click(within(dialog()).getByRole("button", { name: "スコープを足す" }));
    await user.type(within(dialog()).getByLabelText("スコープ 1 の名前"), "messages:read");
    await user.type(within(dialog()).getByLabelText("スコープ 1 の説明"), "メッセージを読む");
    await user.click(within(dialog()).getByRole("button", { name: "スコープを足す" }));
    await user.click(within(dialog()).getByRole("button", { name: "スコープ 2 を外す" }));
    await user.click(within(dialog()).getByRole("button", { name: "登録する" }));

    expect(await screen.findByText("https://chat.example.com/api")).toBeTruthy();
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(api.handle("GET", "/api/v3/apis").body).toMatchObject({
      items: expect.arrayContaining([
        expect.objectContaining({
          identifier: "https://chat.example.com/api",
          name: "チャット",
          description: "",
          scopes: [{ name: "messages:read", description: "メッセージを読む" }],
        }),
      ]),
    });
  });

  it("shows the API's input errors under the inputs, a scope's under its row", async () => {
    renderApp("/admin/apis", "admin");
    const user = userEvent.setup();
    await screen.findByText("社内 Wiki");

    await user.click(screen.getByRole("button", { name: "API を登録" }));
    await user.type(within(dialog()).getByLabelText(/^識別子/), "http://chat.example.com/api");
    for (const name of ["ok", "Bad", "ok"]) {
      await user.click(within(dialog()).getByRole("button", { name: "スコープを足す" }));
      const rows = within(dialog()).getAllByLabelText(/^スコープ \d+ の名前$/);
      await user.type(rows[rows.length - 1], name);
    }
    await user.click(within(dialog()).getByRole("button", { name: "登録する" }));

    expect(await within(dialog()).findByText(/^https の URL/)).toBeTruthy();
    expect(within(dialog()).getByText("入力してください。")).toBeTruthy();
    const rows = within(dialog()).getAllByRole("listitem");
    expect(within(rows[0]).queryByText(/./, { selector: "p" })).toBeNull();
    expect(within(rows[1]).getByText(/^英小文字で始め/)).toBeTruthy();
    expect(within(rows[2]).getByText("同じ名前のスコープがあります。")).toBeTruthy();
  });

  it("says why when the identifier is taken", async () => {
    renderApp("/admin/apis", "admin");
    const user = userEvent.setup();
    await screen.findByText("社内 Wiki");

    await user.click(screen.getByRole("button", { name: "API を登録" }));
    await user.type(within(dialog()).getByLabelText(/^識別子/), "https://wiki.example.com/api");
    await user.type(within(dialog()).getByLabelText("名前"), "二つ目の Wiki");
    await user.click(within(dialog()).getByRole("button", { name: "登録する" }));

    expect(await within(dialog()).findByRole("alert")).toHaveProperty("textContent", "[UAP003] 同じ識別子の API がすでにあります。");
  });

  it("closes the dialog without registering, with the button or Esc", async () => {
    const { api } = renderApp("/admin/apis", "admin");
    const user = userEvent.setup();
    await screen.findByText("社内 Wiki");

    await user.click(screen.getByRole("button", { name: "API を登録" }));
    await user.type(within(dialog()).getByLabelText("名前"), "途中");
    await user.click(within(dialog()).getByRole("button", { name: "閉じる" }));

    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    await user.click(screen.getByRole("button", { name: "API を登録" }));
    await user.type(within(dialog()).getByLabelText("名前"), "{Escape}");
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    expect((api.handle("GET", "/api/v3/apis").body as { items: unknown[] }).items).toHaveLength(2);
  });
});
