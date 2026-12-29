import { createRemoteJWKSet, errors, jwtVerify, type JWTPayload } from "jose";
import { logError } from "./auth-app-error.js";
import { readEnvironment } from "./environment.js";
import { RequestRefused } from "./request-refused.js";

/** Who calls the app's API: another app, for a person or as one of its system users. */
export type Caller = Readonly<{ token: string; clientId: string; scopes: readonly string[]; jti: string }> &
  (Readonly<{ userId: number; systemUserId: null }> | Readonly<{ userId: null; systemUserId: string }>);

/** null if the request has none; "" if it has no token where one should be. */
export function bearerToken(request: Request): string | null {
  const found = /^Bearer(?: +(.*))?$/i.exec(request.headers.get("Authorization") ?? "");
  return found && (found[1] ?? "");
}

/** The tokens of the auth app that other apps call the API of this app with. */
export class AccessTokens {
  readonly #issuerUrl: string;
  readonly #apiIdentifier: string;
  readonly #keys: ReturnType<typeof createRemoteJWKSet>;

  constructor(issuerUrl: string, apiIdentifier: string) {
    this.#issuerUrl = issuerUrl;
    this.#apiIdentifier = apiIdentifier;
    this.#keys = createRemoteJWKSet(new URL(`${issuerUrl}/.well-known/jwks.json`), {
      cacheMaxAge: 3600_000, // the auth app's Cache-Control
      cooldownDuration: 60_000, // a token can name any key, so an unknown one must not ask each time
      timeoutDuration: 5_000,
    });
  }

  /** Throws RequestRefused unless token has all of the scopes. */
  async caller(token: string | null, scopes: readonly [string, ...string[]]): Promise<Caller> {
    if (!token) {
      throw new RequestRefused(401, "トークンがありません。", { "WWW-Authenticate": "Bearer" });
    }
    const caller = await this.#read(token);
    if (!scopes.every((scope) => caller.scopes.includes(scope))) {
      throw new RequestRefused(403, "トークンのスコープが足りません。", {
        "WWW-Authenticate": `Bearer error="insufficient_scope", scope="${scopes.join(" ")}"`,
      });
    }
    return caller;
  }

  async #read(token: string): Promise<Caller> {
    let caller: Caller | null;
    try {
      // The auth app's ADR-020 §3. typ: it signs ID tokens with the same keys.
      const { payload } = await jwtVerify(token, this.#keys, {
        algorithms: ["RS256"],
        typ: "at+jwt",
        issuer: this.#issuerUrl,
        audience: this.#apiIdentifier,
        clockTolerance: 30,
        requiredClaims: ["sub", "exp", "iat", "jti", "client_id"],
      });
      caller = callerOf(token, payload);
    } catch (e) {
      if (e instanceof errors.JWTExpired) throw invalidToken("トークンの期限が切れています。");
      if (isAboutTheToken(e)) throw invalidToken("トークンが正しくありません。");
      logError("a token cannot be checked: the auth app gives no keys", e);
      throw new RequestRefused(503, "認証アプリから鍵を取れないため、トークンを確かめられません。");
    }
    if (caller === null) throw invalidToken("トークンが正しくありません。");
    return caller;
  }
}

function callerOf(token: string, { sub, client_id, jti, scope = "" }: JWTPayload): Caller | null {
  if (
    typeof sub !== "string" ||
    typeof client_id !== "string" ||
    typeof jti !== "string" ||
    typeof scope !== "string"
  ) {
    return null;
  }
  const isUser = /^[1-9][0-9]*$/.test(sub);
  if (!isUser && !sub.startsWith("sysuser-")) return null;
  const app = { token, clientId: client_id, scopes: scope.split(" ").filter((s) => s !== ""), jti };
  return isUser ? { ...app, userId: Number(sub), systemUserId: null } : { ...app, userId: null, systemUserId: sub };
}

/** The other errors are about the auth app's keys: no answer, or not a key set. */
function isAboutTheToken(e: unknown): boolean {
  return (
    e instanceof errors.JWTInvalid ||
    e instanceof errors.JWSInvalid ||
    e instanceof errors.JWTClaimValidationFailed ||
    e instanceof errors.JWSSignatureVerificationFailed ||
    e instanceof errors.JOSEAlgNotAllowed ||
    e instanceof errors.JOSENotSupported ||
    e instanceof errors.JWKSNoMatchingKey ||
    e instanceof errors.JWKSMultipleMatchingKeys
  );
}

function invalidToken(message: string): RequestRefused {
  return new RequestRefused(401, message, { "WWW-Authenticate": 'Bearer error="invalid_token"' });
}

export function accessTokensFromEnvironment(): AccessTokens {
  const names = ["AUTH_ISSUER_URL", "AUTH_API_IDENTIFIER"] as const;
  const env = readEnvironment("ほかのアプリへの API の提供", names);
  return new AccessTokens(env.AUTH_ISSUER_URL, env.AUTH_API_IDENTIFIER);
}
