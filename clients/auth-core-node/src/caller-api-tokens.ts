import { ApiTokens } from "./api-tokens.js";
import { AuthAppError, logError, RefusedByAuthApp } from "./auth-app-error.js";
import type { OtherApi } from "./other-api.js";
import type { IssuedToken, RegisteredApp } from "./registered-app.js";
import { RequestRefused } from "./request-refused.js";

/**
 * The tokens this app goes on to the APIs of other apps with, as the person it is called for: each
 * traded for the token it was called with (the auth app's ADR-010 §2.1). Only for an approved app.
 */
export class CallerApiTokens {
  readonly #app: RegisteredApp;
  readonly #tokens = new ApiTokens((token, api) => this.#trade(token, api));

  constructor(app: RegisteredApp) {
    this.#app = app;
  }

  /** token is of a person. Throws RequestRefused if there is no token for api to have. */
  async get(token: string, api: OtherApi): Promise<string> {
    try {
      return await this.#tokens.get(token, api.identifier);
    } catch (e) {
      if (!(e instanceof AuthAppError)) throw e;
      logError(`no token for ${api.identifier}`, e);
      if (e instanceof RefusedByAuthApp && e.error === "invalid_request") {
        throw new RequestRefused(401, "トークンが使えなくなっています。", {
          "WWW-Authenticate": 'Bearer error="invalid_token"',
        });
      }
      if (e instanceof RefusedByAuthApp && e.error === "invalid_target") {
        throw new RequestRefused(403, "このアプリは、人の代わりにほかのアプリを使うことを許されていません。");
      }
      throw new RequestRefused(503, "認証アプリから、ほかのアプリを使うためのトークンを取れません。");
    }
  }

  #trade(token: string, apiIdentifier: string): Promise<IssuedToken> {
    const { appId, issuerUrl } = this.#app;
    // No scope: all that is granted there, as of who is signed in.
    return this.#app.token(
      async (key) => ({
        grant_type: "urn:ietf:params:oauth:grant-type:token-exchange",
        subject_token: token,
        subject_token_type: "urn:ietf:params:oauth:token-type:access_token",
        resource: apiIdentifier,
        client_assertion_type: "urn:ietf:params:oauth:client-assertion-type:jwt-bearer",
        client_assertion: await key.assertion(appId, appId, issuerUrl),
      }),
      "invalid_client",
    );
  }
}
