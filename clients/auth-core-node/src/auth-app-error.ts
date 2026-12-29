/** The auth app gave no answer the app can use. */
export class AuthAppError extends Error {
  override name = "AuthAppError";
}

/** The sign-in is over: the person signed out of the auth app, was deactivated, or the like. */
export class SignInEnded extends AuthAppError {
  override name = "SignInEnded";
}

/** The auth app's error answer (RFC 6749 §5.2). */
export class RefusedByAuthApp extends AuthAppError {
  override name = "RefusedByAuthApp";
  readonly error: string;

  constructor(error: string, description: string) {
    super(description);
    this.error = error;
  }
}

/** The app needs the approval of an administrator of the auth app (its ADR-026 §8). */
export class AppNotApproved extends AuthAppError {
  override name = "AppNotApproved";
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
