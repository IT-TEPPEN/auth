import * as client from "openid-client";
import { AuthAppError, RefusedByAuthApp, SignInEnded } from "./auth-app-error.js";
import type { OtherApi } from "./other-api.js";
import type { IssuedToken } from "./registered-app.js";

/** What the app remembers while the person is at the auth app. */
export type SignInRequest = Readonly<{ state: string; nonce: string; codeVerifier: string; askedFor: string }>;

export type Tokens = Readonly<{ accessToken: string; refreshToken: string; idToken: string }>;

// The auth app leaves out the scopes the app has no permission for.
const SCOPES = ["openid", "profile", "email", "own-organization:read"];
const ACCESS_TOKEN = "urn:ietf:params:oauth:token-type:access_token";

/** This app as a client of the auth app's single sign-on (the auth app's ADR-010 §2). */
export class OidcClient {
  readonly #config: client.Configuration;
  readonly #configToSignIn: client.Configuration;
  readonly #redirectUri: string;
  readonly #scope: string;
  readonly #resources: readonly string[];

  constructor(
    issuerUrl: string,
    clientId: string,
    clientSecret: string,
    redirectUri: string,
    otherApis: readonly OtherApi[],
  ) {
    const configure = () => {
      const config = new client.Configuration(
        {
          issuer: issuerUrl,
          authorization_endpoint: `${issuerUrl}/oauth2/authorize`,
          token_endpoint: `${issuerUrl}/oauth2/token`,
          userinfo_endpoint: `${issuerUrl}/oauth2/userinfo`,
          end_session_endpoint: `${issuerUrl}/oauth2/logout`,
          jwks_uri: `${issuerUrl}/.well-known/jwks.json`,
          id_token_signing_alg_values_supported: ["RS256"],
        },
        clientId,
        undefined,
        client.ClientSecretBasic(clientSecret),
      );
      config.timeout = 10;
      if (issuerUrl.startsWith("http://")) client.allowInsecureRequests(config);
      return config;
    };
    this.#config = configure();
    // Checks the signature of the ID token too, which openid-client leaves to https otherwise. Not
    // when refreshing: without the keys the new refresh token would be lost, and the old one is used.
    this.#configToSignIn = configure();
    client.enableNonRepudiationChecks(this.#configToSignIn);
    this.#redirectUri = redirectUri;
    // The auth app offers every scope at every resource, its own API included (RFC 8707 §2).
    this.#scope = [...new Set([...SCOPES, ...otherApis.flatMap((api) => api.scopes)])].join(" ");
    this.#resources =
      otherApis.length === 0 ? [] : [`${issuerUrl}/api`, ...new Set(otherApis.map((api) => api.identifier))];
  }

  /** What a sign-in asks the person for: scopes and APIs, separated by spaces. */
  get asksFor(): string {
    return [this.#scope, ...this.#resources].join(" ");
  }

  async authorizationUrl(request: SignInRequest): Promise<URL> {
    const url = client.buildAuthorizationUrl(this.#config, {
      redirect_uri: this.#redirectUri,
      scope: this.#scope,
      state: request.state,
      nonce: request.nonce,
      code_challenge: await client.calculatePKCECodeChallenge(request.codeVerifier),
      code_challenge_method: "S256",
    });
    for (const resource of this.#resources) url.searchParams.append("resource", resource);
    return url;
  }

  /** returnTo is one of the post_logout_redirect_uris the owner registered. */
  signOutUrl(idToken: string, returnTo: string): URL {
    return client.buildEndSessionUrl(this.#config, { id_token_hint: idToken, post_logout_redirect_uri: returnTo });
  }

  /** search is what the auth app sent the person back with. */
  async exchange(request: SignInRequest, search: string): Promise<{ subject: string; tokens: Tokens }> {
    const answer = await asked(() =>
      client.authorizationCodeGrant(this.#configToSignIn, new URL(`${this.#redirectUri}${search}`), {
        expectedState: request.state,
        expectedNonce: request.nonce,
        pkceCodeVerifier: request.codeVerifier,
        idTokenExpected: true,
      }),
    );
    const subject = answer.claims()?.sub;
    if (subject === undefined) throw new AuthAppError("no ID token");
    return { subject, tokens: tokensOf(answer) };
  }

  /** Throws SignInEnded if the auth app does not take the token any more. */
  async refresh(refreshToken: string): Promise<Tokens> {
    return tokensOf(await asked(() => client.refreshTokenGrant(this.#config, refreshToken)));
  }

  /** Returns the token for the API, and the seconds it lasts (RFC 8693). */
  async trade(accessToken: string, apiIdentifier: string): Promise<IssuedToken> {
    const answer = await asked(() =>
      client.genericGrantRequest(this.#config, "urn:ietf:params:oauth:grant-type:token-exchange", {
        subject_token: accessToken,
        subject_token_type: ACCESS_TOKEN,
        resource: apiIdentifier,
      }),
    ).catch((e: unknown) => {
      if (e instanceof AuthAppError && e.cause instanceof client.ResponseBodyError) {
        throw new RefusedByAuthApp(e.cause.error, e.cause.error_description ?? "");
      }
      throw e;
    });
    if (answer.expires_in === undefined) throw new AuthAppError("a token without expires_in");
    return { token: answer.access_token, expiresIn: answer.expires_in };
  }

  /** Throws unless the answer is about subject. */
  async userInfo(accessToken: string, subject: string): Promise<client.UserInfoResponse> {
    return asked(() => client.fetchUserInfo(this.#config, accessToken, subject));
  }
}

async function asked<T>(ask: () => Promise<T>): Promise<T> {
  try {
    return await ask();
  } catch (e) {
    if (e instanceof client.ResponseBodyError && e.error === "invalid_grant") {
      throw new SignInEnded("the auth app takes the token no more", { cause: e });
    }
    throw new AuthAppError("the auth app gave no answer to use", { cause: e });
  }
}

function tokensOf(answer: client.TokenEndpointResponse): Tokens {
  const { access_token: accessToken, refresh_token: refreshToken, id_token: idToken } = answer;
  if (refreshToken === undefined || idToken === undefined) throw new AuthAppError("a token is missing");
  return { accessToken, refreshToken, idToken };
}
