/** The auth app gave no answer the app can use. */
export class AuthAppError extends Error {
  override name = "AuthAppError";
}

/** The sign-in is over: the person signed out of the auth app, was deactivated, or the like. */
export class SignInEnded extends AuthAppError {
  override name = "SignInEnded";
}

/** For the app's log, without what the error quotes: that can be a token. */
export function logError(what: string, error: unknown): void {
  console.error(`[teppen-auth] ${what}: ${describe(error)}`);
}

function describe(error: unknown): string {
  if (!(error instanceof Error)) return "unknown";
  // error: the code the auth app refused with, such as invalid_client.
  const { code, error: refusal } = error as { code?: unknown; error?: unknown };
  const codes = [code, refusal].filter((c) => typeof c === "string").map((c) => ` ${c}`);
  const described = `${error.name}${codes.join("")}: ${error.message}`;
  return error.cause instanceof Error ? `${described} (${describe(error.cause)})` : described;
}
