import type { IssuedToken } from "./registered-app.js";

// The access token of a session is replaced as often, so what the person or the API's owner took back
// stops here as soon as the sign-in would.
const KEPT_SECONDS = 300;
const RENEW_BEFORE_SECONDS = 60;

/**
 * The tokens this process holds for the APIs of other apps, each traded for the access token of a
 * session, or for the one a caller of this app came with.
 */
export class ApiTokens {
  readonly #trade: (accessToken: string, apiIdentifier: string) => Promise<IssuedToken>;
  /** By access token and API: the token, and until when of performance.now. */
  readonly #kept = new Map<string, Readonly<{ token: string; until: number }>>();

  constructor(trade: (accessToken: string, apiIdentifier: string) => Promise<IssuedToken>) {
    this.#trade = trade;
  }

  async get(accessToken: string, apiIdentifier: string): Promise<string> {
    const key = `${accessToken} ${apiIdentifier}`;
    const askedAt = performance.now();
    const kept = this.#kept.get(key);
    if (kept && askedAt < kept.until) return kept.token;
    const { token, expiresIn } = await this.#trade(accessToken, apiIdentifier);
    for (const [other, { until }] of this.#kept) if (askedAt >= until) this.#kept.delete(other);
    const seconds = Math.min(KEPT_SECONDS, expiresIn - RENEW_BEFORE_SECONDS);
    this.#kept.set(key, { token, until: askedAt + seconds * 1000 });
    return token;
  }
}
