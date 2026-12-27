import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import type { MockRole } from "@/mocks/api";
import { renderApp } from "@/test/render";

describe("every page opens at its path", () => {
  const pages: [string, MockRole, string][] = [
    ["/", "user", "連携サービス"],
    ["/admin/users", "admin", "yamada@example.com"],
    ["/admin/organizations", "admin", "大阪支社"],
    ["/admin/sites", "admin", "https://wiki.example.com/"],
    ["/app-registrations", "user", "アプリの承認を申し込む"],
    ["/management-session", "user", "セッション管理"],
    ["/update-password", "user", "パスワード変更"],
    ["/update-user-info", "user", "ユーザ情報更新"],
    ["/sign-in", "anonymous", "Sign in"],
    ["/sign-up", "anonymous", "Sign up"],
    ["/password-reset", "anonymous", "パスワードリセット"],
    ["/update-password-no-login", "anonymous", "パスワードリセット"],
    ["/validate-email", "unverified", "メールアドレス検証"],
    ["/register-user-info", "uninitialized", "ユーザ情報登録"],
  ];

  it.each(pages)("%s (%s)", async (path, role, text) => {
    const { router } = renderApp(path, role);

    expect((await screen.findAllByText(text)).length).toBeGreaterThan(0);
    expect(router.state.location.pathname).toBe(path);
  });
});

// The admin menu has no page of its own: its tabs start at the users.
it("/admin opens the users tab", async () => {
  const { router } = renderApp("/admin", "admin");

  expect(await screen.findByText("yamada@example.com")).toBeTruthy();
  expect(router.state.location.pathname).toBe("/admin/users");
});

describe("pages that need sign-in send the user on", () => {
  it.each([
    ["anonymous", "/sign-in"],
    ["unverified", "/validate-email"],
    ["uninitialized", "/register-user-info"],
  ] as [MockRole, string][])("%s goes to %s", async (role, to) => {
    const { router } = renderApp("/management-session", role);

    await waitFor(() => expect(router.state.location.pathname).toBe(to));
  });
});

describe("sign-in", () => {
  it("follows return_to only within the auth app", async () => {
    const user = userEvent.setup();
    for (const returnTo of ["https://evil.example/", "//evil.example/", "//[", "/\\\\evil.example/"]) {
      const { router, unmount } = renderApp(`/sign-in?return_to=${encodeURIComponent(returnTo)}`, "anonymous");
      await user.type(await screen.findByLabelText(/メールアドレス|email/i), "yamada@example.com");
      await user.type(screen.getByLabelText(/パスワード|password/i), "password1");
      await user.click(screen.getByRole("button", { name: /サインイン|sign in/i }));
      await waitFor(() => expect(router.state.location.pathname).toBe("/"));
      unmount();
    }
  });

  it("signs in and opens the home page", async () => {
    const { router } = renderApp("/sign-in", "anonymous");
    const user = userEvent.setup();

    await user.type(await screen.findByLabelText(/メールアドレス|email/i), "yamada@example.com");
    await user.type(screen.getByLabelText(/パスワード|password/i), "password1");
    await user.click(screen.getByRole("button", { name: /サインイン|sign in/i }));

    await waitFor(() => expect(router.state.location.pathname).toBe("/"));
    expect(await screen.findByText("連携サービス")).toBeInTheDocument();
  });
});
