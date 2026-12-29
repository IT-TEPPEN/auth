import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { renderApp } from "@/test/render";

const registerForm = () => screen.getByRole("form", { name: "秘密の項目の登録" });

// A kind fixes the fields of an item (ADR-016 §2); the API checks them.
describe("kinds of secret items", () => {
  it("registers a PostgreSQL item with its fields, port 5432 and verify-full to start with", async () => {
    const user = userEvent.setup();
    renderApp("/groups/group-mockSales01/secrets/new", "user");

    const form = await screen.findByRole("form", { name: "秘密の項目の登録" });
    await user.click(within(form).getByLabelText(/^PostgreSQL/));
    expect(within(form).queryByLabelText("属性 1 の名前")).toBeNull();
    expect((within(form).getByLabelText("ポート") as HTMLInputElement).value).toBe("5432");
    expect((within(form).getByLabelText("sslmode") as HTMLSelectElement).value).toBe("verify-full");
    expect(within(form).getByLabelText("パスワード").getAttribute("type")).toBe("password");

    await user.type(within(form).getByLabelText(/^名前/), "本番 DB");
    await user.clear(within(form).getByLabelText("ポート"));
    await user.type(within(form).getByLabelText("ポート"), "65536");
    await user.click(within(form).getByRole("button", { name: "登録する" }));
    expect(await within(form).findByText("形式が正しくありません。")).toBeTruthy();
    // host, database, username and password are left empty.
    expect(within(form).getAllByText("入力してください。")).toHaveLength(4);
    expect(within(form).queryByRole("alert")).toBeNull();

    await user.clear(within(registerForm()).getByLabelText("ポート"));
    await user.type(within(registerForm()).getByLabelText("ポート"), "5432");
    await user.type(within(registerForm()).getByLabelText("ホスト名"), "db.internal");
    await user.type(within(registerForm()).getByLabelText("データベース"), "app");
    await user.type(within(registerForm()).getByLabelText("ユーザー名"), "app");
    await user.selectOptions(within(registerForm()).getByLabelText("sslmode"), "require");
    await user.type(within(registerForm()).getByLabelText("パスワード"), "pg-password");
    await user.click(within(registerForm()).getByRole("button", { name: "登録する" }));

    expect(await screen.findByRole("heading", { name: "本番 DB" })).toBeTruthy();
    expect(screen.getByText("PostgreSQL")).toBeTruthy();
    const attributes = screen.getByRole("region", { name: "属性" });
    expect(within(attributes).getByText("db.internal")).toBeTruthy();
    expect(within(attributes).getByText("require")).toBeTruthy();
    expect(screen.queryByText("pg-password")).toBeNull();

    // The new version takes the same field.
    await user.click(screen.getByRole("button", { name: "差し替える" }));
    const replace = screen.getByRole("form", { name: "秘密の差し替え" });
    expect(within(replace).queryByLabelText("秘密の欄 1 の名前")).toBeNull();
    await user.type(within(replace).getByLabelText("パスワード"), "new-password");
    await user.click(within(replace).getByRole("button", { name: "差し替える" }));
    const value = await screen.findByRole("region", { name: "秘密の値" });
    await waitFor(() => expect(within(value).getByText("2")).toBeTruthy());
  });

  it("rotates a PostgreSQL password after asking, and says why it could not", async () => {
    const user = userEvent.setup();
    const asked = vi.spyOn(window, "confirm").mockReturnValue(false);
    const register = async (host: string) => {
      const { unmount } = renderApp("/groups/group-mockSales01/secrets/new", "user");
      const form = await screen.findByRole("form", { name: "秘密の項目の登録" });
      await user.click(within(form).getByLabelText(/^PostgreSQL/));
      await user.type(within(form).getByLabelText(/^名前/), "本番 DB");
      await user.type(within(form).getByLabelText("ホスト名"), host);
      await user.type(within(form).getByLabelText("データベース"), "app");
      await user.type(within(form).getByLabelText("ユーザー名"), "app");
      await user.type(within(form).getByLabelText("パスワード"), "pg-password");
      await user.click(within(form).getByRole("button", { name: "登録する" }));
      return { value: await screen.findByRole("region", { name: "秘密の値" }), unmount };
    };

    const { value, unmount } = await register("db.internal");
    await user.click(within(value).getByRole("button", { name: "今すぐ入れ替える" }));
    expect(asked).toHaveBeenCalledOnce();
    expect(within(value).getByText("1")).toBeTruthy();
    asked.mockReturnValue(true);
    await user.click(within(value).getByRole("button", { name: "今すぐ入れ替える" }));
    await waitFor(() => expect(within(value).getByText("2")).toBeTruthy());

    const manage = screen.getByRole("region", { name: "管理" });
    await user.selectOptions(within(manage).getByLabelText("自動の入れ替え"), "90");
    await user.click(within(manage).getByRole("button", { name: "間隔を変える" }));
    expect(await within(value).findByText("90 日ごと")).toBeTruthy();
    unmount();

    const unreachable = await register("db.invalid");
    await user.click(within(unreachable.value).getByRole("button", { name: "今すぐ入れ替える" }));
    expect((await within(unreachable.value).findByRole("alert")).textContent).toMatch(/^\[USE021\]/);
    expect(within(unreachable.value).getByText("1")).toBeTruthy();
    expect(await screen.findByText("入れ替えに失敗")).toBeTruthy();
    asked.mockRestore();
  });

  it("offers to rotate only the kinds that can", async () => {
    renderApp("/groups/group-mockSales01/secrets/secret-mockSlack01", "user");
    const value = await screen.findByRole("region", { name: "秘密の値" });
    expect(within(value).getByRole("button", { name: "差し替える" })).toBeTruthy();
    expect(within(value).queryByRole("button", { name: "今すぐ入れ替える" })).toBeNull();
  });

  it("registers a GitLab token with its scopes, and warns of an http URL", async () => {
    const user = userEvent.setup();
    renderApp("/groups/group-mockSales01/secrets/new", "user");

    const form = await screen.findByRole("form", { name: "秘密の項目の登録" });
    await user.click(within(form).getByLabelText(/^GitLab のプロジェクトアクセストークン/));
    await user.type(within(form).getByLabelText(/^名前/), "CI のトークン");
    await user.type(within(form).getByLabelText("GitLab の URL"), "http://gitlab.internal");
    expect(within(form).getByText(/暗号化されない接続です/)).toBeTruthy();
    await user.type(within(form).getByLabelText("プロジェクト ID"), "1234");
    const scopes = within(form).getByRole("group", { name: "範囲" });
    await user.click(within(scopes).getByLabelText("self_rotate"));
    await user.click(within(scopes).getByLabelText("read_repository"));
    await user.selectOptions(within(form).getByLabelText("役割"), "Developer");
    await user.type(within(form).getByLabelText("トークン"), "glpat-xxxx");
    await user.click(within(form).getByRole("button", { name: "登録する" }));

    expect(await screen.findByRole("heading", { name: "CI のトークン" })).toBeTruthy();
    const attributes = screen.getByRole("region", { name: "属性" });
    expect(within(attributes).getByText("read_repository,self_rotate")).toBeTruthy();
    // The path was left out.
    expect(within(attributes).queryByText("project_path")).toBeNull();
    expect(screen.queryByText("glpat-xxxx")).toBeNull();
  });

  it("registers an SSH item with a private key pasted in, and shows the host key's fingerprint", async () => {
    const user = userEvent.setup();
    renderApp("/groups/group-mockSales01/secrets/new", "user");

    const form = await screen.findByRole("form", { name: "秘密の項目の登録" });
    await user.click(within(form).getByLabelText(/^SSH（秘密鍵）/));
    expect((within(form).getByLabelText("ポート") as HTMLInputElement).value).toBe("22");
    await user.type(within(form).getByLabelText(/^名前/), "db1 への SSH");
    await user.type(within(form).getByLabelText("ホスト名"), "db1.internal");
    await user.type(within(form).getByLabelText("ユーザー名"), "deploy");
    await user.type(within(form).getByLabelText("ホスト鍵"), "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIOMqqnkVzrm0SdG6UOoqKLsabgH5C9okWi0dh2l9GKJl root@db1");
    const privateKey = within(form).getByLabelText("秘密鍵");
    expect(privateKey.tagName).toBe("TEXTAREA");
    await user.type(privateKey, "-----BEGIN OPENSSH PRIVATE KEY-----{enter}b3BlbnNzaA{enter}-----END OPENSSH PRIVATE KEY-----");
    await user.click(within(form).getByRole("button", { name: "登録する" }));

    expect(await screen.findByRole("heading", { name: "db1 への SSH" })).toBeTruthy();
    const attributes = screen.getByRole("region", { name: "属性" });
    // Kept without the comment; the fingerprint is the one golang.org/x/crypto/ssh gives, as ssh-keygen -l shows it.
    expect(within(attributes).getByText("ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIOMqqnkVzrm0SdG6UOoqKLsabgH5C9okWi0dh2l9GKJl")).toBeTruthy();
    expect(await within(attributes).findByText("指紋 SHA256:+DiY3wvvV6TuJJhbpZisF/zLDA0zPMSvHdkr4UvCOqU")).toBeTruthy();
    expect(screen.queryByText(/b3BlbnNzaA/)).toBeNull();
  });
});
