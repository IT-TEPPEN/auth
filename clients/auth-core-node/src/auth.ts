import { type AccessTokens, accessTokensFromEnvironment, bearerToken } from "./access-tokens.js";
import { Admission, type Allowed, type Who } from "./admission.js";
import { CallerApiTokens } from "./caller-api-tokens.js";
import { Person, SystemUser } from "./identities.js";
import type { KeyStore } from "./key-store.js";
import type { OtherApi } from "./other-api.js";
import { registeredAppFromEnvironment } from "./registered-app.js";
import { RequestRefused } from "./request-refused.js";
import type { Route } from "./route.js";
import type { SessionStore } from "./session-store.js";
import { SetupPage } from "./setup-page.js";
import { SignIn, signInSettingsFromEnvironment } from "./sign-in.js";
import { fetchWith } from "./system-user-fetch.js";
import { SystemUserTokens } from "./system-user-tokens.js";

export type AuthOptions = Readonly<{
  /** For people to sign in to this app. */
  sessionStore?: SessionStore;
  /**
   * For the approval of this app, which it needs to go on to other apps for those who come from one, and
   * to call them as a system user of its own.
   */
  keyStore?: KeyStore;
  /** Those a Person who signs in can have tokens for. */
  otherApis?: readonly OtherApi[];
}>;

/** Decides who gets in to this app, as clients/contract/README.md says. */
export class Auth {
  /** What the framework serves, right under the app's URL. */
  readonly routes: readonly Route[];
  readonly #signIn: SignIn | null;
  readonly #callerApiTokens: CallerApiTokens | null;
  readonly #systemUserTokens: SystemUserTokens | null;
  #accessTokens: AccessTokens | null = null;

  constructor({ sessionStore, keyStore, otherApis }: AuthOptions) {
    this.#signIn = sessionStore ? new SignIn(signInSettingsFromEnvironment(), sessionStore, otherApis) : null;
    const app = keyStore ? registeredAppFromEnvironment(keyStore) : null;
    this.#callerApiTokens = app && new CallerApiTokens(app);
    this.#systemUserTokens = app && new SystemUserTokens(app);
    this.routes = [...(this.#signIn?.routes ?? []), ...(app ? new SetupPage(app).routes : [])];
  }

  /** For when the app starts: throws if allowed or the settings let in nobody, or others than meant. */
  admission(...allowed: Allowed): Admission {
    const admission = new Admission(allowed);
    if (admission.scopes !== null) this.#accessTokens ??= accessTokensFromEnvironment();
    else if (this.#signIn === null) throw new Error("画面から来た人を通すには、サインイン状態の置き場（sessionStore）が必要です。");
    return admission;
  }

  /**
   * Who makes the request. Throws RequestRefused unless admission lets them in. What refusal makes of a
   * RequestRefused is thrown where a Person has no token for an API.
   */
  async authorize<A extends Allowed>(
    request: Request,
    admission: Admission,
    refusal: (refused: RequestRefused) => unknown,
  ): Promise<Who<A>> {
    const { scopes } = admission;
    const token = bearerToken(request);
    // A token is never made up for by a sign-in: the app that sent it must learn that it is wrong.
    const isForApps = token !== null || !admission.allows(Person) || this.#signIn === null;
    const who =
      scopes !== null && isForApps
        ? await this.#caller(token, admission, scopes, refusal)
        : await this.#person(request, refusal);
    return who as Who<A>;
  }

  /** Throws RequestRefused unless a person is signed in, or the request is one of routes. */
  async requireSignIn(request: Request): Promise<void> {
    const { pathname } = new URL(request.url);
    if (this.routes.some(({ path }) => path === pathname)) return;
    await this.#signedIn().profile(request);
  }

  /** The answer to a request that was refused. */
  refuse(request: Request, refused: RequestRefused): Response {
    return this.#signIn?.refuse(request, refused) ?? refused.response();
  }

  /**
   * fetch for the API of another app: calls it as a system user of this app. apiIdentifier is the
   * identifier of that API, as the auth app shows it.
   */
  fetchAsSystemUser(apiIdentifier: string, systemUserId = process.env["AUTH_SYSTEM_USER_ID"]): typeof fetch {
    return fetchWith(() => {
      if (this.#systemUserTokens === null) {
        throw new Error("システムユーザーとして API を呼ぶには、アプリの鍵の置き場（keyStore）が必要です。");
      }
      // Refused only when it is used: an app has none until it has run and been approved.
      if (!systemUserId) {
        throw new Error(
          "API を呼ぶには、環境変数 AUTH_SYSTEM_USER_ID が必要です。認証アプリのアプリの画面で作ったシステムユーザーの ID を設定してください。",
        );
      }
      return this.#systemUserTokens.of(systemUserId, apiIdentifier);
    });
  }

  #signedIn(): SignIn {
    if (this.#signIn === null) throw new Error("サインインを求めるには、サインイン状態の置き場（sessionStore）が必要です。");
    return this.#signIn;
  }

  async #person(request: Request, refusal: (refused: RequestRefused) => unknown): Promise<Person> {
    const signIn = this.#signedIn();
    const profile = await signIn.profile(request);
    return new Person(profile.id, null, profile, ending(refusal, (api) => signIn.apiToken(request, api)));
  }

  async #caller(
    token: string | null,
    admission: Admission,
    scopes: readonly [string, ...string[]],
    refusal: (refused: RequestRefused) => unknown,
  ): Promise<Person | SystemUser> {
    const caller = await (this.#accessTokens ??= accessTokensFromEnvironment()).caller(token, scopes);
    if (caller.systemUserId !== null) {
      if (!admission.allows(SystemUser)) {
        throw new RequestRefused(403, "この API は、システムユーザーとしては呼べません。人の代わりに呼んでください。");
      }
      return new SystemUser(caller.systemUserId, caller);
    }
    if (!admission.allows(Person)) {
      throw new RequestRefused(403, "この API は、人の代わりには呼べません。システムユーザーとして呼んでください。");
    }
    return new Person(
      caller.userId,
      caller,
      null,
      ending(refusal, async (api) => {
        if (this.#callerApiTokens === null) {
          throw new Error("ほかのアプリから来た人として次の API を呼ぶには、アプリの鍵の置き場（keyStore）が必要です。");
        }
        return this.#callerApiTokens.get(caller.token, api);
      }),
    );
  }
}

function ending(
  refusal: (refused: RequestRefused) => unknown,
  trade: (api: OtherApi) => Promise<string>,
): (api: OtherApi) => Promise<string> {
  return async (api) => {
    try {
      return await trade(api);
    } catch (e) {
      throw e instanceof RequestRefused ? refusal(e) : e;
    }
  };
}
