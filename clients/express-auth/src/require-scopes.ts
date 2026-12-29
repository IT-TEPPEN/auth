import type { IncomingMessage } from "node:http";
import { type AccessTokens, accessTokensFromEnvironment, type Caller, RequestRefused } from "@teppen/auth-core";
import type { RequestHandler } from "express";
import { handler } from "./web.js";

let accessTokens: AccessTokens | undefined; // one for all routes, with the keys of the auth app it keeps

const callers = new WeakMap<IncomingMessage, Caller>();

/** Lets in the other apps whose token has all of the scopes, and nobody else. */
export function requireScopes(scope: string, ...more: string[]): RequestHandler {
  const tokens = (accessTokens ??= accessTokensFromEnvironment());
  return handler(async (request, req) => {
    try {
      callers.set(req, await tokens.caller(request, [scope, ...more]));
      return null;
    } catch (e) {
      if (e instanceof RequestRefused) return e.response();
      throw e;
    }
  });
}

/** Who makes a request that requireScopes let in. */
export function getCaller(req: IncomingMessage): Caller {
  const caller = callers.get(req);
  if (caller === undefined) throw new Error("getCaller は、requireScopes を付けた API の中で使ってください。");
  return caller;
}
