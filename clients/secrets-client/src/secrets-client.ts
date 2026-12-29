import { AppKey } from "./app-key.js";
import { type Answer, post } from "./auth-app.js";
import { TakeOutRefusedError } from "./errors.js";
import { Kept } from "./kept.js";
import { SystemUserToken } from "./system-user-token.js";
import { readTakenOut, type TakenOutSecret } from "./taken-out-secret.js";

export type SecretsClientOptions = {
  /** The auth app's public URL (its ISSUER_URL). */
  issuerUrl: string;
  /** The app's ID at the auth app (app-…). */
  appId: string;
  /** The system user that takes secrets out (sysuser-…). */
  systemUserId: string;
  /** The app's approved key: an EC P-256 private key in PEM. */
  privateKey: string;
  /** Replaces the global fetch, for example to go through a proxy. */
  fetch?: typeof fetch;
};

/** Chooses the one item of kind whose attributes have all these values. */
export type ItemCondition = { kind: string; attributes?: Readonly<Record<string, string>> };

/** An item's ID (secret-…), or a condition. */
export type ItemChoice = string | ItemCondition;

/** Takes secrets out of the auth app and keeps each for as long as the auth app allows. */
export class SecretsClient {
  readonly #secretsUrl: string;
  readonly #fetch: typeof fetch;
  readonly #token: SystemUserToken;
  readonly #kept = new Map<string, Kept<TakenOutSecret>>();

  constructor({ issuerUrl, appId, systemUserId, privateKey, fetch = globalThis.fetch }: SecretsClientOptions) {
    const issuer = issuerUrl.replace(/\/+$/, "");
    this.#secretsUrl = `${issuer}/api/v3/secrets`;
    this.#fetch = fetch;
    this.#token = new SystemUserToken({
      issuerUrl: issuer,
      appId,
      systemUserId,
      key: new AppKey(privateKey),
      resource: `${issuer}/apis/api-secrets`,
      fetch,
    });
  }

  /** Do not keep the answer: ask again at each use, which seldom calls the auth app. */
  takeOut(item: ItemChoice): Promise<TakenOutSecret> {
    return this.#keptFor(item).get();
  }

  /**
   * Runs work with the secret. If work fails with an error that isRefused tells is the secret being
   * refused, the secret is taken out again and work runs once more, but only with a new secret.
   */
  async use<T>(item: ItemChoice, work: (secret: TakenOutSecret) => T | Promise<T>, isRefused: (error: unknown) => boolean): Promise<T> {
    const secret = await this.takeOut(item);
    try {
      return await work(secret);
    } catch (error) {
      if (!isRefused(error)) {
        throw error;
      }
      this.#keptFor(item).discard(secret);
      const now = await this.takeOut(item);
      if (now.id === secret.id && now.version === secret.version) {
        throw error;
      }
      return await work(now);
    }
  }

  #keptFor(item: ItemChoice): Kept<TakenOutSecret> {
    const key = keyOf(item);
    let kept = this.#kept.get(key);
    if (!kept) {
      const chosen = typeof item === "string" ? item : { kind: item.kind, attributes: { ...item.attributes } };
      kept = new Kept(async () => {
        const { secret, maxAgeMs } = readTakenOut(await this.#request(chosen));
        return { value: secret, maxAgeMs };
      });
      this.#kept.set(key, kept);
    }
    return kept;
  }

  async #request(item: ItemChoice): Promise<Answer> {
    const token = await this.#token.get();
    let answer = await this.#post(item, token);
    if (answer.status === 401) {
      // The auth app may have changed its signing key since.
      this.#token.discard(token);
      answer = await this.#post(item, await this.#token.get());
    }
    const { status, body } = answer;
    if (status !== 200) {
      throw new TakeOutRefusedError(
        status,
        String(body.code ?? status),
        String(body.detail ?? ""),
        typeof body.request_id === "string" ? body.request_id : undefined,
      );
    }
    return answer;
  }

  #post(item: ItemChoice, token: string): Promise<Answer> {
    const authorization = { Authorization: `Bearer ${token}` };
    return typeof item === "string"
      ? post(this.#fetch, `${this.#secretsUrl}/${encodeURIComponent(item)}/take-out`, null, authorization)
      : post(this.#fetch, `${this.#secretsUrl}/take-out`, JSON.stringify(item), { ...authorization, "Content-Type": "application/json" });
  }
}

/** The same for the same attributes in another order. */
function keyOf(item: ItemChoice): string {
  if (typeof item === "string") {
    return JSON.stringify(item);
  }
  return JSON.stringify([item.kind, Object.entries(item.attributes ?? {}).sort(([a], [b]) => (a < b ? -1 : 1))]);
}
