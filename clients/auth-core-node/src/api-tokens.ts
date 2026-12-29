import type { OidcClient } from "./oidc-client.js";

// The access token of a session is replaced as often, so what the person or the API's owner took back
// stops here as soon as the sign-in would.
const KEPT_SECONDS = 300;
const RENEW_BEFORE_SECONDS = 60;

/** The tokens this process holds for the APIs of other apps, each traded for the access token of a session. */
export class ApiTokens {
  readonly #client: OidcClient;
  /** By access token and API: the token, and until when of performance.now. */
  readonly #kept = new Map<string, Readonly<{ token: string; until: number }>>();

  constructor(client: OidcClient) {
    this.#client = client;
  }

  async get(accessToken: string, apiIdentifier: string): Promise<string> {
    const key = `${accessToken} ${apiIdentifier}`;
    const askedAt = performance.now();
    const kept = this.#kept.get(key);
    if (kept && askedAt < kept.until) return kept.token;
    const { token, expiresIn } = await this.#client.trade(accessToken, apiIdentifier);
    for (const [other, { until }] of this.#kept) if (askedAt >= until) this.#kept.delete(other);
    const seconds = Math.min(KEPT_SECONDS, expiresIn - RENEW_BEFORE_SECONDS);
    this.#kept.set(key, { token, until: askedAt + seconds * 1000 });
    return token;
  }
}
