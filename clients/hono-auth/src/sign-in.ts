import {
  RequestRefused,
  type SessionStore,
  type SignedInUser,
  SignIn,
  signInSettingsFromEnvironment,
} from "@teppen/auth-core";
import { Hono, type MiddlewareHandler } from "hono";

/**
 * routes are /auth/sign-in, /auth/callback, /auth/me and /auth/sign-out: app.route("/", routes).
 * requireSignIn lets in the people who are signed in to this app, and sends who opens a page to sign
 * in; c.var.signedInUser is who it is.
 */
export function createSignIn(sessionStore: SessionStore): {
  routes: Hono;
  requireSignIn: MiddlewareHandler<{ Variables: { signedInUser: SignedInUser } }>;
} {
  const signIn = new SignIn(signInSettingsFromEnvironment(), sessionStore);
  const routes = new Hono();
  for (const { method, path, answer } of signIn.routes) routes.on(method, path, (c) => answer(c.req.raw));
  const paths = signIn.routes.map((route) => route.path);
  return {
    routes,
    requireSignIn: async (c, next) => {
      // An app that asks for it everywhere still has to let people sign in.
      if (paths.includes(c.req.path)) return next();
      try {
        c.set("signedInUser", await signIn.signedInUser(c.req.raw));
      } catch (e) {
        if (e instanceof RequestRefused) return signIn.refuse(c.req.raw, e);
        throw e;
      }
      return next();
    },
  };
}
