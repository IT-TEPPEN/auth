import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { renderApp } from "@/test/render";
import { createAnotherUserSchema } from "./schemas/schema-create-another-user";

// Not everyone has a PHS: a blank field is sent as null (the API checks 4 characters otherwise).
describe("the PHS number is optional", () => {
  it("registers user info with a blank PHS number", async () => {
    const { router } = renderApp("/register-user-info", "uninitialized");
    const user = userEvent.setup();

    await user.type(await screen.findByLabelText("社員番号"), "12345678901");
    await user.type(screen.getByLabelText("姓"), "山田");
    await user.type(screen.getByLabelText("名"), "花子");
    await user.click(screen.getByRole("button", { name: "登録" }));

    await waitFor(() => expect(router.state.location.pathname).toBe("/"));
  });

  it("updates user info after clearing the PHS number", async () => {
    vi.spyOn(window, "alert").mockImplementation(() => {});
    const { router } = renderApp("/update-user-info", "user");
    const user = userEvent.setup();

    const phs = await screen.findByLabelText("PHS番号 (4桁、任意)");
    await user.clear(phs);
    await user.click(screen.getByRole("button", { name: /更新/ }));

    await waitFor(() => expect(window.alert).toHaveBeenCalledWith("ユーザ情報を更新しました。"));
    await waitFor(() => expect(router.state.location.pathname).toBe("/"));
  });

  it("lets an admin create a user without a PHS number", () => {
    const base = { email: "new@example.com", employee_num: "12345678901", last_name: "山田", first_name: "花子" };

    expect(createAnotherUserSchema.safeParse({ ...base, phs_number: "" }).success).toBe(true);
    expect(createAnotherUserSchema.safeParse({ ...base, phs_number: "1234" }).success).toBe(true);
    expect(createAnotherUserSchema.safeParse({ ...base, phs_number: "12a4" }).success).toBe(false);
  });
});
