import {
  type OtherApi,
  RequestRefused,
  type SessionStore,
  type SignedInUser,
  SignIn,
  signInSettingsFromEnvironment,
} from "@teppen/auth-core";
import { type Context, Hono, type MiddlewareHandler } from "hono";
import { HTTPException } from "hono/http-exception";
import type { ContentfulStatusCode } from "hono/utils/http-status";

/**
 * routes are /auth/sign-in, /auth/callback, /auth/me and /auth/sign-out: app.route("/", routes).
 * requireSignIn lets in the people who are signed in to this app, and sends who opens a page to sign
 * in; c.var.signedInUser is who it is.
 * apiToken is the token to call api, one of otherApis, with as the person who makes the request. If
 * there is none, it throws an HTTPException with the answer.
 */
export function createSignIn(
  sessionStore: SessionStore,
  otherApis: readonly OtherApi[] = [],
): {
  routes: Hono;
  requireSignIn: MiddlewareHandler<{ Variables: { signedInUser: SignedInUser } }>;
  apiToken: (c: Context, api: OtherApi) => Promise<string>;
} {
  const signIn = new SignIn(signInSettingsFromEnvironment(), sessionStore, otherApis);
  const routes = new Hono();
  for (const { method, path, answer } of signIn.routes) routes.on(method, path, (c) => answer(c.req.raw));
  return {
    routes,
    requireSignIn: async (c, next) => {
      if (signIn.isToSignIn(c.req.raw)) return next();
      try {
        c.set("signedInUser", await signIn.signedInUser(c.req.raw));
      } catch (e) {
        if (e instanceof RequestRefused) return signIn.refuse(c.req.raw, e);
        throw e;
      }
      return next();
    },
    apiToken: async (c, api) => {
      try {
        return await signIn.apiToken(c.req.raw, api);
      } catch (e) {
        if (!(e instanceof RequestRefused)) throw e;
        const res = signIn.refuse(c.req.raw, e);
        throw new HTTPException(res.status as ContentfulStatusCode, { res });
      }
    },
  };
}
