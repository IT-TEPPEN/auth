import { type AccessTokens, accessTokensFromEnvironment, type Caller, RequestRefused } from "@teppen/auth-core";
import type { MiddlewareHandler } from "hono";

let accessTokens: AccessTokens | undefined; // one for all routes, with the keys of the auth app it keeps

/** Lets in the other apps whose token has all of the scopes, and nobody else. c.var.caller is who calls. */
export function requireScopes(scope: string, ...more: string[]): MiddlewareHandler<{ Variables: { caller: Caller } }> {
  const tokens = (accessTokens ??= accessTokensFromEnvironment());
  return async (c, next) => {
    try {
      c.set("caller", await tokens.caller(c.req.raw, [scope, ...more]));
    } catch (e) {
      if (e instanceof RequestRefused) return e.response();
      throw e;
    }
    return next();
  };
}
