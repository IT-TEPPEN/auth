import * as client from "openid-client";
import { AuthAppError, SignInEnded } from "./auth-app-error.js";

/** What the app remembers while the person is at the auth app. */
export type SignInRequest = Readonly<{ state: string; nonce: string; codeVerifier: string }>;

export type Tokens = Readonly<{ accessToken: string; refreshToken: string; idToken: string }>;

// The auth app leaves out the scopes the app has no permission for.
const SCOPE = "openid profile email own-organization:read";

/** This app as a client of the auth app's single sign-on (the auth app's ADR-010 §2). */
export class OidcClient {
  readonly #config: client.Configuration;
  readonly #configToSignIn: client.Configuration;
  readonly #redirectUri: string;

  constructor(issuerUrl: string, clientId: string, clientSecret: string, redirectUri: string) {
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
  }

  async authorizationUrl(request: SignInRequest): Promise<URL> {
    return client.buildAuthorizationUrl(this.#config, {
      redirect_uri: this.#redirectUri,
      scope: SCOPE,
      state: request.state,
      nonce: request.nonce,
      code_challenge: await client.calculatePKCECodeChallenge(request.codeVerifier),
      code_challenge_method: "S256",
    });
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
