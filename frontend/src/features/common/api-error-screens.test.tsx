import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import { renderApp } from "@/test/render";

// When the API rejects an input, the screen says which field and why (it used to say only
// "入力内容が不適切です。").
describe("screens show why the API rejected an input", () => {
  it("registering user info shows each field's error under it", async () => {
    renderApp("/register-user-info", "uninitialized");
    const user = userEvent.setup();

    await user.type(await screen.findByLabelText("社員番号"), "12345678901");
    await user.type(screen.getByLabelText("姓"), "   "); // spaces only
    await user.type(screen.getByLabelText("名"), "花子");
    await user.type(screen.getByLabelText("PHS番号 (4桁、任意)"), "12");
    await user.click(screen.getByRole("button", { name: "登録" }));

    expect(await screen.findByText("入力内容に誤りがあります。")).toBeInTheDocument();
    const lastName = screen.getByLabelText("姓").closest("div")!.parentElement!;
    expect(within(lastName).getByText("1文字以上で入力してください。")).toBeInTheDocument();
    const phs = screen.getByLabelText("PHS番号 (4桁、任意)").closest("div")!.parentElement!;
    expect(within(phs).getByText("4文字以上で入力してください。")).toBeInTheDocument();
  });

  it("updating user info shows the error under the field", async () => {
    renderApp("/update-user-info", "user");
    const user = userEvent.setup();

    await user.clear(await screen.findByLabelText("名"));
    await user.click(screen.getByRole("button", { name: /更新/ }));

    const firstName = screen.getByLabelText("名").closest("div")!.parentElement!;
    expect(await within(firstName).findByText("1文字以上で入力してください。")).toBeInTheDocument();
  });

  it("signing up names the field and the reason", async () => {
    renderApp("/sign-up", "anonymous");
    const user = userEvent.setup();

    await user.type(await screen.findByLabelText("メールアドレス"), "new@example.com");
    await user.type(screen.getByLabelText("Password"), "short");
    await user.type(screen.getByLabelText("Password (Confirm)"), "short");
    await user.click(screen.getByRole("button", { name: /sign up|サインアップ|登録/i }));

    const message = await screen.findByText(/入力内容に誤りがあります。/);
    expect(message.textContent).toBe("入力内容に誤りがあります。\nパスワード: 8文字以上で入力してください。");
  });
});
