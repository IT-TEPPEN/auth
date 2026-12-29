import type { AppKey } from "./app-key.js";
import { AppKeyRepository } from "./app-keys.js";
import { Approval } from "./approval.js";
import { AppNotApproved, AuthAppError, RefusedByAuthApp } from "./auth-app-error.js";
import { readEnvironment } from "./environment.js";
import type { KeyStore } from "./key-store.js";
import { postForm } from "./oauth2.js";

export type IssuedToken = Readonly<{ token: string; expiresIn: number }>;

/** This app, as registered on the auth app, with the key it proves itself with. */
export class RegisteredApp {
  readonly appId: string;
  readonly issuerUrl: string;
  readonly keys: AppKeyRepository;

  constructor(appId: string, issuerUrl: string, keys: AppKeyRepository) {
    this.appId = appId;
    this.issuerUrl = issuerUrl;
    this.keys = keys;
  }

  async approval(): Promise<Approval> {
    return Approval.ask(await this.keys.find(), this.appId, this.issuerUrl);
  }

  /** Puts a newly approved key in the place of the one before. */
  async keep(approval: Approval): Promise<void> {
    if (approval.newlyApproved !== null) await this.keys.approveNext(approval.newlyApproved);
  }

  /**
   * The token the auth app gives for form, signed with the approved key. keyRefused is the error by
   * which the auth app refuses the key.
   */
  async token(form: (key: AppKey) => Promise<Record<string, string>>, keyRefused: string): Promise<IssuedToken> {
    const { approved: key } = await this.keys.find();
    let refused: RefusedByAuthApp | null = null;
    if (key !== null) {
      try {
        return await this.#ask(await form(key));
      } catch (e) {
        if (!(e instanceof RefusedByAuthApp) || e.error !== keyRefused) throw e;
        refused = e;
      }
    }
    // Perhaps the next key has been approved since.
    const approval = await this.approval();
    await this.keep(approval);
    const now = approval.approved;
    if (now === null) {
      throw new AppNotApproved(
        `アプリ ${this.appId} は、認証アプリで承認されていません。${this.issuerUrl}/apps/${this.appId} で申し込んでください。`,
      );
    }
    if (key !== null && refused !== null && (await now.thumbprint()) === (await key.thumbprint())) {
      throw refused; // not about the key
    }
    return this.#ask(await form(now));
  }

  async #ask(form: Record<string, string>): Promise<IssuedToken> {
    const { access_token: token, expires_in: expiresIn } = await postForm(`${this.issuerUrl}/oauth2/token`, form);
    if (typeof token !== "string" || typeof expiresIn !== "number") throw new AuthAppError("the auth app gave no token");
    return { token, expiresIn };
  }
}

export function registeredAppFromEnvironment(keyStore: KeyStore): RegisteredApp {
  const env = readEnvironment("アプリの承認", ["AUTH_ISSUER_URL", "AUTH_APP_ID"]);
  return new RegisteredApp(env.AUTH_APP_ID, env.AUTH_ISSUER_URL, new AppKeyRepository(env.AUTH_APP_ID, keyStore));
}
