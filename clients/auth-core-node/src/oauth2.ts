import { AuthAppError, RefusedByAuthApp } from "./auth-app-error.js";

/** Calls an endpoint of the auth app under /oauth2, whose errors are RFC 6749 §5.2. */
export async function postForm(url: string, form: Record<string, string>): Promise<Record<string, unknown>> {
  let status: number;
  let answer: unknown;
  try {
    const response = await fetch(url, {
      method: "POST",
      body: new URLSearchParams(form),
      redirect: "manual",
      signal: AbortSignal.timeout(10_000),
    });
    status = response.status;
    answer = await response.json();
  } catch (e) {
    throw new AuthAppError("the auth app gave no answer to use", { cause: e });
  }
  if (typeof answer !== "object" || answer === null) throw new AuthAppError("the auth app gave no object");
  const { error, error_description: description } = answer as Record<string, unknown>;
  if (status === 200) return answer as Record<string, unknown>;
  if (status < 500 && typeof error === "string") throw new RefusedByAuthApp(error, String(description ?? ""));
  throw new AuthAppError(`the auth app answered ${status}`);
}
