import { describe, expect, it } from "vitest";
import { describeApiError } from "./api-error";

const httpError = (status: number, data: unknown) => ({ response: { status, data } });

describe("describeApiError", () => {
  it("shows the API's message as it is", () => {
    const d = describeApiError(httpError(409, { detail: "[UAU002] 指定されたメールアドレスは既に登録されています。" }));
    expect(d).toEqual({ message: "[UAU002] 指定されたメールアドレスは既に登録されています。", fields: {} });
  });

  it("says which field is wrong and why", () => {
    const d = describeApiError(
      httpError(400, {
        detail: [
          { msg: "1文字以上で入力してください。", name: "last_name", type: "string_too_short" },
          { msg: "4文字以上で入力してください。", name: "phs_number", type: "string_too_short" },
        ],
      }),
      { withFields: true }
    );
    expect(d.fields).toEqual({ last_name: "1文字以上で入力してください。", phs_number: "4文字以上で入力してください。" });
    expect(d.message).toBe("入力内容に誤りがあります。\n姓: 1文字以上で入力してください。\nPHS番号: 4文字以上で入力してください。");
  });

  it("puts FastAPI's English errors into Japanese", () => {
    const d = describeApiError(
      httpError(422, { detail: [{ input: {}, loc: ["body", "email"], msg: "Field required", type: "missing" }] }),
      { withFields: true }
    );
    expect(d.fields).toEqual({ email: "入力してください。" });
    expect(d.message).toBe("入力内容に誤りがあります。\nメールアドレス: 入力してください。");
  });

  it("lists the fields only when asked (the form shows them under the inputs otherwise)", () => {
    const d = describeApiError(httpError(400, { detail: [{ msg: "8文字以上で入力してください。", name: "password" }] }));
    expect(d.message).toBe("入力内容に誤りがあります。");
  });

  it("explains a failure without a message from the API", () => {
    expect(describeApiError(new Error("Network Error")).message).toMatch(/サーバーに接続できませんでした/);
    expect(describeApiError(httpError(500, "Internal Server Error")).message).toMatch(/サーバーでエラーが発生しました/);
    expect(describeApiError(httpError(403, {})).message).toBe("この操作をする権限がありません。");
  });

  it("reads the problem details of /api/v3 like the older shape", () => {
    const forbidden = describeApiError(httpError(403, { type: "about:blank", status: 403, code: "UAL001", detail: "監査ログの閲覧が許可されていません。" }));
    expect(forbidden).toEqual({ message: "[UAL001] 監査ログの閲覧が許可されていません。", fields: {} });

    const input = describeApiError(
      httpError(400, {
        type: "about:blank", status: 400, code: "UCM001", detail: "入力に誤りがあります。",
        errors: [{ in: "body", field: "email", code: "missing", message: "入力してください。" }],
      }),
      { withFields: true }
    );
    expect(input.fields).toEqual({ email: "入力してください。" });
    expect(input.message).toBe("入力内容に誤りがあります。\nメールアドレス: 入力してください。");
  });
});
