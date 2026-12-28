/** Every error of this library. None carries a secret, a token or the app's key. */
export abstract class SecretsClientError extends Error {
  override get name(): string {
    return this.constructor.name;
  }
}

/** The auth app issued no token (RFC 6749 §5.2): the settings of the app or the system user are wrong. */
export class TokenRefusedError extends SecretsClientError {
  readonly status: number;
  /** Such as invalid_grant or invalid_scope. */
  readonly error: string;

  constructor(status: number, error: string, description: string) {
    super(`認証アプリがトークンを出しませんでした: ${error} ${description}`.trimEnd());
    this.status = status;
    this.error = error;
  }
}

/** The auth app refused to hand the secret out (RFC 9457). */
export class TakeOutRefusedError extends SecretsClientError {
  readonly status: number;
  /** The auth app's code, such as USE015. */
  readonly code: string;
  /** Finds the request in the auth app's logs. */
  readonly requestId: string | undefined;

  constructor(status: number, code: string, detail: string, requestId: string | undefined) {
    super(`認証アプリが秘密の取り出しを断りました: [${code}] ${detail}`);
    this.status = status;
    this.code = code;
    this.requestId = requestId;
  }
}

/** The auth app could not be reached, failed, or answered something else. Trying later may work. */
export class AuthAppUnavailableError extends SecretsClientError {}
