// Turns an error from the API into text for the screen, so that a rejected input says why.
//
// The API answers in three shapes:
//   {"detail": "[UAU002] 指定されたメールアドレスは既に登録されています。"}            a single message
//   {"detail": [{"name": "last_name", "msg": "1文字以上で入力してください。", ...}]} an invalid value (Japanese)
//   {"detail": [{"loc": ["body", "email"], "type": "missing", "msg": "Field required"}]}
//                                                                         a request the API could not read (English)
// and /api/v3 answers problem details (RFC 9457, ADR-018):
//   {"code": "UAL001", "detail": "監査ログの閲覧が許可されていません。", "errors": [{"field": "from", "message": "…"}]}

export type ApiErrorDescription = {
  // One message for the whole form. With withFields, it also lists each field's error on its own line.
  message: string;
  // Field (request property) -> what is wrong with it, for showing under the input.
  fields: Record<string, string>;
};

// Names shown to users for the request properties.
const fieldLabels: Record<string, string> = {
  email: "メールアドレス",
  password: "パスワード",
  new_password: "新しいパスワード",
  code: "検証コード",
  employee_num: "社員番号",
  last_name: "姓",
  first_name: "名",
  phs_number: "PHS番号",
  name: "名前",
  parent: "親組織",
  url: "URL",
  repository_url: "リポジトリの URL",
  public_key: "公開鍵",
  usecase: "アプリ",
  description: "説明",
  scopes: "スコープ",
  authorization_details_types: "権限の書き方の名前（type）",
};

// Japanese for the messages FastAPI writes in English.
const typeMessages: Record<string, string> = {
  missing: "入力してください。",
  string_type: "文字で入力してください。",
  int_type: "数値で入力してください。",
  int_parsing: "数値で入力してください。",
  bool_type: "はい・いいえで指定してください。",
  bool_parsing: "はい・いいえで指定してください。",
  list_type: "一覧で指定してください。",
  json_invalid: "送信した内容を読み取れませんでした。",
  model_attributes_type: "送信した内容を読み取れませんでした。",
};

type FieldProblem = { name?: unknown; loc?: unknown; type?: unknown; msg?: unknown };

function fieldOf(p: FieldProblem): string {
  if (typeof p.name === "string") return p.name;
  if (Array.isArray(p.loc)) {
    const last = [...p.loc].reverse().find((x) => typeof x === "string" && x !== "body");
    if (typeof last === "string") return last;
  }
  return "";
}

function messageOf(p: FieldProblem): string {
  const translated = typeof p.type === "string" ? typeMessages[p.type] : undefined;
  if (Array.isArray(p.loc) && translated) return translated; // the English ones
  if (typeof p.msg === "string" && p.msg) return p.msg;
  return translated ?? "正しい形式で入力してください。";
}

function fallbackFor(status: number | undefined): string {
  switch (status) {
    case undefined:
      return "サーバーに接続できませんでした。通信環境を確かめて、もう一度お試しください。";
    case 401:
      return "サインインの有効期限が切れました。もう一度サインインしてください。";
    case 403:
      return "この操作をする権限がありません。";
    default:
      return status >= 500
        ? "サーバーでエラーが発生しました。時間をおいて、もう一度お試しください。"
        : "処理に失敗しました。";
  }
}

export function fieldLabel(field: string): string {
  return fieldLabels[field] ?? field;
}

type Problem = { code?: unknown; detail?: unknown; errors?: unknown };
type InputError = { field?: unknown; message?: unknown };

// The same text as the older shape: "[code] detail", and each field's message.
function describeProblem(p: Problem, withFields: boolean): ApiErrorDescription | undefined {
  if (typeof p.code !== "string" || typeof p.detail !== "string") return undefined;
  const message = `[${p.code}] ${p.detail}`;
  if (!Array.isArray(p.errors) || p.errors.length === 0) return { message, fields: {} };
  const fields: Record<string, string> = {};
  const lines: string[] = [];
  for (const e of p.errors as InputError[]) {
    const field = typeof e.field === "string" ? e.field : "";
    const text = typeof e.message === "string" && e.message ? e.message : "正しい形式で入力してください。";
    if (field && !(field in fields)) fields[field] = text;
    lines.push(field ? `${fieldLabel(field)}: ${text}` : text);
  }
  const head = "入力内容に誤りがあります。";
  return { message: withFields ? [head, ...lines].join("\n") : head, fields };
}

export function describeApiError(err: unknown, options: { withFields?: boolean } = {}): ApiErrorDescription {
  const response = (err as { response?: { status?: number; data?: unknown } } | null)?.response;
  const problem = response?.data && typeof response.data === "object" ? describeProblem(response.data as Problem, !!options.withFields) : undefined;
  if (problem) return problem;
  const detail = (response?.data as { detail?: unknown } | undefined)?.detail;

  if (typeof detail === "string" && detail) {
    return { message: detail, fields: {} };
  }
  if (Array.isArray(detail) && detail.length > 0) {
    const fields: Record<string, string> = {};
    const lines: string[] = [];
    for (const p of detail as FieldProblem[]) {
      const field = fieldOf(p);
      const message = messageOf(p);
      if (field && !(field in fields)) fields[field] = message;
      lines.push(field ? `${fieldLabel(field)}: ${message}` : message);
    }
    const head = "入力内容に誤りがあります。";
    return { message: options.withFields ? [head, ...lines].join("\n") : head, fields };
  }
  return { message: fallbackFor(response?.status), fields: {} };
}

// Shows the API's field errors under the inputs of a react-hook-form form. Returns false if the
// error named no field of the form (show the message instead).
export function setFieldErrors<F extends string>(
  fields: Record<string, string>,
  formFields: readonly F[],
  setError: (name: F, error: { type: string; message: string }) => void
): boolean {
  let shown = false;
  for (const name of formFields) {
    if (fields[name]) {
      setError(name, { type: "server", message: fields[name] });
      shown = true;
    }
  }
  return shown;
}
