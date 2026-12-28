import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import { renderApp } from "@/test/render";

const row = (text: string) => screen.getAllByRole("row").find((r) => within(r).queryByText(text))!;

// The admin's list of every app (ADR-026 §1): who owns it and what API it has.
describe("admin apps tab", () => {
  it("lists every app with its owners and API, the scopes approved on request, and the auth app's own API", async () => {
    const { api } = renderApp("/admin/apps", "admin");
    api.handle("PATCH", "/api/v3/apis/api-a1b2c3d4", {
      version: 1,
      scopes: [
        { name: "pages:read", description: "ページを読む", grant_policy: "on_request" },
        { name: "pages:write", description: "ページを書く" },
        { name: "pages:comment", description: "コメントを書く", grant_policy: "on_request_by_approved_app" },
      ],
    });

    const wiki = row((await screen.findByRole("cell", { name: "社内 Wiki" })).textContent!);
    expect(within(wiki).getByText(/山田 太郎（yamada@example.com）\s+佐藤 花子（sato@example.com）/)).toBeTruthy();
    expect(within(wiki).getByText("https://auth.example.com/apis/api-a1b2c3d4")).toBeTruthy();
    expect(within(wiki).getByText("pages:read pages:write pages:comment")).toBeTruthy();
    expect(within(wiki).getByText("pages:read")).toBeTruthy(); // approved on request
    expect(within(wiki).getByText("pages:comment")).toBeTruthy(); // approved on request by approved apps
    expect(screen.getByText("承認したアプリには申し込むと許すスコープ")).toBeTruthy();
    expect(within(row("監視")).getByText("API なし")).toBeTruthy();
    const self = row("認証アプリ（認証アプリ自身）");
    expect(within(self).getByText("https://auth.example.com/api")).toBeTruthy();
    expect(within(self).getByText("sites:read own-organization:read")).toBeTruthy();
    expect(within(self).queryByRole("link")).toBeNull();
    const secrets = row("秘密の保管（認証アプリ自身）");
    expect(within(secrets).getByText("https://auth.example.com/apis/api-secrets")).toBeTruthy();
    expect(within(secrets).getAllByText("secrets:read").length).toBe(2); // and approved on request by approved apps
  });

  it("opens an app on the apps screen", async () => {
    const user = userEvent.setup();
    const { router } = renderApp("/admin/apps", "admin");

    await user.click(await screen.findByRole("link", { name: "監視" }));

    expect(router.state.location.pathname).toBe("/apps/app-mockMon01");
    expect(await screen.findByRole("heading", { name: "監視" })).toBeTruthy();
  });
});
