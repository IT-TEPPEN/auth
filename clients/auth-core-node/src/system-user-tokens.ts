import type { IssuedToken, RegisteredApp } from "./registered-app.js";

const RENEW_BEFORE_SECONDS = 60;

/** The app's token for an API, as one of its system users (the auth app's ADR-026 §8). */
export class SystemUserToken {
  readonly #issue: () => Promise<IssuedToken>;
  /** One request to the auth app is enough for all who wait for the token. */
  #issued: Promise<Readonly<{ token: string; renewAt: number }>> | null = null;

  constructor(issue: () => Promise<IssuedToken>) {
    this.#issue = issue;
  }

  async get(): Promise<string> {
    const issued = (this.#issued ??= this.#renew());
    const { token, renewAt } = await issued;
    if (performance.now() < renewAt) return token;
    if (this.#issued === issued) this.#issued = this.#renew();
    return (await (this.#issued ??= this.#renew())).token;
  }

  /** token was refused. Another request may have got a new one since. */
  async discard(token: string): Promise<void> {
    const issued = this.#issued;
    if (issued === null) return;
    const current = await issued.catch(() => null);
    if (current?.token === token && this.#issued === issued) this.#issued = null;
  }

  #renew(): Promise<Readonly<{ token: string; renewAt: number }>> {
    const askedAt = performance.now();
    const issued = this.#issue().then(({ token, expiresIn }) => ({
      token,
      renewAt: askedAt + (expiresIn - RENEW_BEFORE_SECONDS) * 1000,
    }));
    // A failure is not kept: the next request asks again.
    issued.catch(() => {
      if (this.#issued === issued) this.#issued = null;
    });
    return issued;
  }
}

/** The tokens this process holds as the system users of the app. Only for an approved app. */
export class SystemUserTokens {
  readonly #app: RegisteredApp;
  readonly #tokens = new Map<string, SystemUserToken>();

  constructor(app: RegisteredApp) {
    this.#app = app;
  }

  of(systemUserId: string, apiIdentifier: string): SystemUserToken {
    const key = `${systemUserId} ${apiIdentifier}`;
    let token = this.#tokens.get(key);
    if (token === undefined) {
      token = new SystemUserToken(() => this.#issue(systemUserId, apiIdentifier));
      this.#tokens.set(key, token);
    }
    return token;
  }

  #issue(systemUserId: string, apiIdentifier: string): Promise<IssuedToken> {
    const { appId, issuerUrl } = this.#app;
    return this.#app.token(
      async (key) => ({
        grant_type: "urn:ietf:params:oauth:grant-type:jwt-bearer",
        assertion: await key.assertion(appId, systemUserId, issuerUrl),
        resource: apiIdentifier,
      }),
      "invalid_grant",
    );
  }
}
