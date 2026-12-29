import { randomBytes } from "node:crypto";
import { ApiTokens } from "./api-tokens.js";
import { AppSessions, SESSION_SECONDS, type Session, type SignedInUser } from "./app-sessions.js";
import { AuthAppError, ExchangeRefused, logError, SignInEnded } from "./auth-app-error.js";
import { cookie, readCookies } from "./cookies.js";
import { readEnvironment } from "./environment.js";
import { OidcClient, type SignInRequest } from "./oidc-client.js";
import type { OtherApi } from "./other-api.js";
import { RequestRefused } from "./request-refused.js";
import type { SessionStore } from "./session-store.js";

export type SignInSettings = Readonly<{
  issuerUrl: string;
  appId: string;
  clientSecret: string;
  /** This app's own URL, as browsers see it. */
  appUrl: string;
}>;

export type Route = Readonly<{
  method: "GET" | "POST";
  path: string;
  answer: (request: Request) => Promise<Response>;
}>;

const SIGN_IN_SECONDS = 600; // the auth app keeps the request as long

/** People sign in to this app with the auth app, as clients/contract/README.md says. */
export class SignIn {
  /** What the framework serves, right under the app's URL. */
  readonly routes: readonly Route[];
  readonly #appUrl: string;
  readonly #origin: string;
  readonly #isHttps: boolean;
  readonly #sessionCookie: string;
  readonly #client: OidcClient;
  readonly #sessions: AppSessions;
  readonly #otherApis: readonly OtherApi[];
  readonly #apiTokens: ApiTokens;

  constructor(settings: SignInSettings, store: SessionStore, otherApis: readonly OtherApi[] = []) {
    this.#appUrl = settings.appUrl;
    this.#origin = originOf(settings.appUrl);
    this.#isHttps = settings.appUrl.startsWith("https://");
    // __Host-: no other host of the domain can set it.
    this.#sessionCookie = `${this.#isHttps ? "__Host-" : ""}teppen_auth_${settings.appId}`;
    this.#client = new OidcClient(
      settings.issuerUrl,
      settings.appId,
      settings.clientSecret,
      `${settings.appUrl}/auth/callback`,
      otherApis,
    );
    this.#sessions = new AppSessions(store, this.#client);
    this.#otherApis = otherApis;
    this.#apiTokens = new ApiTokens(this.#client);
    this.routes = [
      { method: "GET", path: "/auth/sign-in", answer: (request) => this.#start(request) },
      { method: "GET", path: "/auth/callback", answer: (request) => this.#comeBack(request) },
      { method: "GET", path: "/auth/me", answer: (request) => orRefusal(() => this.#me(request)) },
      { method: "POST", path: "/auth/sign-out", answer: (request) => orRefusal(() => this.#signOut(request)) },
    ];
  }

  /** An app that asks everybody to sign in still has to let them: it leaves these requests to routes. */
  isToSignIn(request: Request): boolean {
    const { pathname } = new URL(request.url);
    return this.routes.some(({ path }) => path === pathname);
  }

  /** Throws RequestRefused unless a person signed in to this app may make the request. */
  async signedInUser(request: Request): Promise<SignedInUser> {
    return (await this.#session(request)).user;
  }

  /**
   * The token to call api with as the person who makes the request. Throws RequestRefused also if there
   * is none to have.
   */
  async apiToken(request: Request, api: OtherApi): Promise<string> {
    if (!this.#otherApis.includes(api)) {
      throw new Error(`${api.identifier} は、サインインのときに頼む API に入っていません。`);
    }
    const { access_token: accessToken } = await this.#session(request);
    try {
      return await this.#apiTokens.get(accessToken, api.identifier).catch(async (e: unknown) => {
        if (!(e instanceof ExchangeRefused) || e.error !== "invalid_request") throw e;
        // The access token is no longer taken: the sign-in may be over.
        const renewed = await this.#session(request, accessToken);
        return this.#apiTokens.get(renewed.access_token, api.identifier);
      });
    } catch (e) {
      if (!(e instanceof AuthAppError)) throw e;
      logError(`no token for ${api.identifier}`, e);
      if (e instanceof ExchangeRefused && e.error === "invalid_target") {
        throw new RequestRefused(403, "このアプリは、あなたの代わりにほかのアプリを使うことを許されていません。");
      }
      throw new RequestRefused(503, "認証アプリから、ほかのアプリを使うためのトークンを取れません。");
    }
  }

  async #session(request: Request, refusedToken?: string): Promise<Session> {
    const id = readCookies(request).get(this.#sessionCookie);
    if (!id) throw new RequestRefused(401, "サインインしていません。");
    if (!["GET", "HEAD", "OPTIONS"].includes(request.method)) this.#refuseOtherPages(request);
    let session: Session | null;
    try {
      session = await this.#sessions.find(id, refusedToken);
    } catch (e) {
      if (!(e instanceof AuthAppError)) throw e;
      logError("cannot tell whether a person is still signed in", e);
      throw new RequestRefused(503, "認証アプリに、サインインを確かめられません。");
    }
    if (session === null) throw new RequestRefused(401, "サインインしていません。");
    return session;
  }

  /** The answer of a server that makes its own pages: who opens one is sent to sign in. */
  refuse(request: Request, refused: RequestRefused): Response {
    if (refused.status !== 401 || request.method !== "GET" || !showsAPage(request)) return refused.response();
    const { pathname, search } = new URL(request.url);
    return redirect(this.#signInUrl(pathname + search));
  }

  /** The browser sends the cookie also with what a page of another app on the domain makes it send. */
  #refuseOtherPages(request: Request): void {
    if (request.headers.get("Origin") !== this.#origin) {
      throw new RequestRefused(403, "このアプリの画面からの呼び出しではありません。");
    }
  }

  async #start(request: Request): Promise<Response> {
    const asked: SignInRequest = {
      state: random(32),
      nonce: random(32),
      codeVerifier: random(48),
      askedFor: this.#client.asksFor,
    };
    const returnTo = pathOfApp(new URL(request.url).searchParams.get("return_to") ?? "/");
    const url = await this.#client.authorizationUrl(asked);
    return redirect(
      url.href,
      this.#cookie(this.#requestCookie(asked.state), encode({ asked, returnTo }), SIGN_IN_SECONDS),
    );
  }

  async #comeBack(request: Request): Promise<Response> {
    const { search, searchParams } = new URL(request.url);
    const state = searchParams.get("state") ?? "";
    const name = this.#requestCookie(state);
    const remembered = decode(readCookies(request).get(name));
    if (remembered === null) {
      return this.#failed("サインインの途中の情報がありません。時間がたったか、別のブラウザで開いています。", "/");
    }
    const returnTo = pathOfApp(remembered.returnTo);
    const response = await this.#finish(request, remembered.asked, searchParams.get("error"), search, returnTo);
    response.headers.append("Set-Cookie", this.#cookie(name, "", 0));
    return response;
  }

  async #finish(
    request: Request,
    asked: SignInRequest,
    error: string | null,
    search: string,
    returnTo: string,
  ): Promise<Response> {
    if (error !== null) {
      if (error === "access_denied") return this.#failed("このアプリへのサインインが許可されませんでした。", returnTo);
      logError("the auth app did not sign the person in", new Error(JSON.stringify(error)));
      return this.#failed("認証アプリでサインインできませんでした。", returnTo);
    }
    let id: string;
    try {
      const { subject, tokens } = await this.#client.exchange(asked, search);
      id = await this.#sessions.start(subject, tokens, asked.askedFor);
    } catch (e) {
      if (!(e instanceof AuthAppError)) throw e;
      logError("a person cannot be signed in", e);
      return this.#failed(
        e instanceof SignInEnded
          ? "認証アプリが、サインインを受け付けませんでした。"
          : "認証アプリにつながらないか、答えを確かめられませんでした。",
        returnTo,
      );
    }
    const before = readCookies(request).get(this.#sessionCookie);
    if (before) await this.#sessions.end(before);
    return redirect(new URL(returnTo, this.#origin).href, this.#cookie(this.#sessionCookie, id, SESSION_SECONDS));
  }

  async #me(request: Request): Promise<Response> {
    return json(await this.signedInUser(request));
  }

  /**
   * Ends the session, and tells where the page goes to sign out of the auth app too: else the next
   * visit would sign the person in again.
   */
  async #signOut(request: Request): Promise<Response> {
    this.#refuseOtherPages(request);
    let nextUrl = `${this.#appUrl}/`;
    const id = readCookies(request).get(this.#sessionCookie);
    if (id) {
      const idToken = await this.#sessions.findIdToken(id);
      await this.#sessions.end(id);
      if (idToken !== null) nextUrl = this.#client.signOutUrl(idToken, nextUrl).href;
    }
    const forget = this.#cookie(this.#sessionCookie, "", 0);
    return showsAPage(request) ? redirect(nextUrl, forget) : json({ next_url: nextUrl }, forget);
  }

  /** One for each sign-in under way, such as those of two tabs. */
  #requestCookie(state: string): string {
    return `${this.#sessionCookie}_${state.slice(0, 16)}`;
  }

  #cookie(name: string, value: string, maxAge: number): string {
    return cookie(name, value, maxAge, this.#isHttps);
  }

  #signInUrl(returnTo: string): string {
    return `${this.#appUrl}/auth/sign-in?${new URLSearchParams({ return_to: returnTo })}`;
  }

  #failed(why: string, returnTo: string): Response {
    return new Response(
      `<!DOCTYPE html>
<html lang="ja"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>サインインできませんでした</title>
<style>body{font:15px/1.7 system-ui,sans-serif;color:#0f172a;max-width:560px;margin:0 auto;padding:48px 20px}</style>
</head><body><h1>サインインできませんでした</h1><p>${why}</p>
<p><a href="${this.#signInUrl(returnTo).replaceAll("&", "&amp;").replaceAll('"', "&quot;")}">もう一度サインインする</a></p></body></html>`,
      {
        status: 400,
        headers: {
          "Content-Type": "text/html; charset=utf-8",
          "Cache-Control": "no-store",
          "Content-Security-Policy": "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'",
        },
      },
    );
  }
}

export function signInSettingsFromEnvironment(): SignInSettings {
  const names = ["AUTH_ISSUER_URL", "AUTH_APP_ID", "AUTH_CLIENT_SECRET", "AUTH_APP_URL"] as const;
  const env = readEnvironment("サインイン", names);
  return {
    issuerUrl: env.AUTH_ISSUER_URL,
    appId: env.AUTH_APP_ID,
    clientSecret: env.AUTH_CLIENT_SECRET,
    appUrl: env.AUTH_APP_URL,
  };
}

function originOf(appUrl: string): string {
  const url = URL.parse(appUrl);
  if (!url || !/^https?:$/.test(url.protocol) || url.search || url.hash || appUrl.endsWith("/")) {
    throw new Error(`環境変数 AUTH_APP_URL は、http か https の URL を、末尾の / なしで設定してください: ${appUrl}`);
  }
  return url.origin;
}

/** The browser shows the answer itself: a link or a form, not a call of a script. */
function showsAPage(request: Request): boolean {
  // Not Sec-Fetch-Mode: browsers leave it out for apps on http.
  return request.headers.get("Accept")?.includes("text/html") ?? false;
}

/** returnTo if it is a path of this app, or else its top: a link may not lead to another site. */
function pathOfApp(returnTo: string): string {
  // Browsers read \ as /, and drop control characters.
  // eslint-disable-next-line no-control-regex
  return /^\/(?![/\\])[^\\\x00-\x20\x7f]{0,1500}$/.test(returnTo) ? returnTo : "/";
}

async function orRefusal(answer: () => Promise<Response>): Promise<Response> {
  try {
    return await answer();
  } catch (e) {
    if (e instanceof RequestRefused) return e.response();
    throw e;
  }
}

function json(value: unknown, ...cookies: string[]): Response {
  return withCookies(Response.json(value, { headers: { "Cache-Control": "no-store" } }), cookies);
}

function redirect(url: string, ...cookies: string[]): Response {
  return withCookies(
    new Response(null, { status: 303, headers: { Location: url, "Cache-Control": "no-store" } }),
    cookies,
  );
}

function withCookies(response: Response, cookies: readonly string[]): Response {
  for (const value of cookies) response.headers.append("Set-Cookie", value);
  return response;
}

function random(bytes: number): string {
  return randomBytes(bytes).toString("base64url");
}

type Remembered = Readonly<{ asked: SignInRequest; returnTo: string }>;

function encode({ asked, returnTo }: Remembered): string {
  const { state, nonce, codeVerifier, askedFor } = asked;
  return Buffer.from(JSON.stringify([state, nonce, codeVerifier, askedFor, returnTo])).toString("base64url");
}

function decode(value: string | undefined): Remembered | null {
  try {
    const values: unknown = JSON.parse(Buffer.from(value ?? "", "base64url").toString());
    if (!Array.isArray(values) || values.length !== 5 || !values.every((v) => typeof v === "string")) return null;
    const [state, nonce, codeVerifier, askedFor, returnTo] = values as [string, string, string, string, string];
    return { asked: { state, nonce, codeVerifier, askedFor }, returnTo };
  } catch {
    return null;
  }
}
