import { z } from "zod";

export const email = z
  .string()
  .min(1, "メールアドレスを入力してください。")
  .email("メールアドレスを入力してください。");

export const employeeNumber = z
  .string()
  .regex(/^\d{11}$/, "社員番号(11桁)を入力してください。");

export const password = z
  .string()
  .min(8, "8文字以上で入力してください。")
  .max(50, "50文字以内で入力してください。")
  .regex(/[0-9]+/, {
    message: "数字,小文字(a-z),大文字(A-Z)をそれぞれ1文字以上使用してください",
  })
  .regex(/[a-z]+/, {
    message: "数字,小文字(a-z),大文字(A-Z)をそれぞれ1文字以上使用してください",
  })
  .regex(/[A-Z]+/, {
    message: "数字,小文字(a-z),大文字(A-Z)をそれぞれ1文字以上使用してください",
  });

export const name = z
  .string()
  .trim()
  .min(1, "1文字以上で入力してください。")
  .max(50, "50文字以内で入力してください。");

// Optional: some users have no PHS. Blank is allowed; otherwise 4 digits.
export const phsNumber = z
  .string()
  .trim()
  .regex(/^(\d{4})?$/, "4桁の数字を入力してください（持っていなければ空のまま）。");
