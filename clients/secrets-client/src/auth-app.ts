import { AuthAppUnavailableError } from "./errors.js";

const TIMEOUT_MS = 10_000;

export type Fields = Record<string, unknown>;
export type Answer = { status: number; body: Fields };

export const isFields = (value: unknown): value is Fields =>
  typeof value === "object" && value !== null && !Array.isArray(value);

/** Posts to the auth app. A failure of the auth app itself is an error; a refusal (4xx) is an answer. */
export async function post(fetcher: typeof fetch, url: string, body: string | URLSearchParams | null, headers: Record<string, string>): Promise<Answer> {
  let status: number;
  let text: string;
  try {
    // A redirect is not followed: it would carry the assertion to another place.
    const response = await fetcher(url, {
      method: "POST",
      body,
      headers,
      redirect: "error",
      signal: AbortSignal.timeout(TIMEOUT_MS),
    });
    status = response.status;
    text = await response.text();
  } catch (cause) {
    throw new AuthAppUnavailableError(`認証アプリにつながりません: ${url}`, { cause });
  }
  if (status >= 500) {
    throw new AuthAppUnavailableError(`認証アプリでエラーが起きました: ${status} ${url}`);
  }
  // The answer is not quoted, nor the parser's error, which quotes it: it could hold a secret.
  const answer = parse(text);
  if (!isFields(answer)) {
    throw new AuthAppUnavailableError(`認証アプリの答えを読めません: ${status} ${url}`);
  }
  return { status, body: answer };
}

function parse(text: string): unknown {
  try {
    return JSON.parse(text);
  } catch {
    return undefined;
  }
}
