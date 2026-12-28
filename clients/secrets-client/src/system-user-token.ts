import type { AppKey } from "./app-key.js";
import { post } from "./auth-app.js";
import { AuthAppUnavailableError, TokenRefusedError } from "./errors.js";
import { Kept, type Obtained } from "./kept.js";

const RENEW_BEFORE_SECONDS = 60;

export type SystemUserTokenSettings = {
  issuerUrl: string;
  appId: string;
  systemUserId: string;
  key: AppKey;
  /** The identifier of the API the token is for (RFC 8707). */
  resource: string;
  fetch: typeof fetch;
};

/** The app's token for one API, as one of its system users. */
export class SystemUserToken extends Kept<string> {
  constructor(settings: SystemUserTokenSettings) {
    super(() => request(settings));
  }
}

async function request({ issuerUrl, appId, systemUserId, key, resource, fetch }: SystemUserTokenSettings): Promise<Obtained<string>> {
  const { status, body } = await post(
    fetch,
    `${issuerUrl}/oauth2/token`,
    new URLSearchParams({
      grant_type: "urn:ietf:params:oauth:grant-type:jwt-bearer",
      assertion: key.assertion(appId, systemUserId, issuerUrl),
      resource,
    }),
    {},
  );
  if (status !== 200) {
    throw new TokenRefusedError(status, String(body.error ?? status), String(body.error_description ?? ""));
  }
  if (typeof body.access_token !== "string" || typeof body.expires_in !== "number") {
    throw new AuthAppUnavailableError("認証アプリの答えがトークンではありません。");
  }
  return { value: body.access_token, maxAgeMs: (body.expires_in - RENEW_BEFORE_SECONDS) * 1000 };
}
