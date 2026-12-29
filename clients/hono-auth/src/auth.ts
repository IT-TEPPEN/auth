import { type Allowed, Auth, type AuthOptions, RequestRefused, type Who } from "@teppen/auth-core";
import { Hono, type MiddlewareHandler } from "hono";
import { HTTPException } from "hono/http-exception";
import type { ContentfulStatusCode } from "hono/utils/http-status";

/**
 * routes are those under /auth and /auth-setup: app.route("/", routes).
 * authorize(Person) lets in the people who are signed in to this app; with scopes also those another app
 * calls for, if its token has all of the scopes. SystemUser lets in the system users of other apps.
 * Nobody else gets in. c.var.who is who makes the request.
 * requireSignIn lets nobody in without signing in, and sends who opens a page to sign in.
 * fetchAsSystemUser(identifier of an API) is fetch for that API, as a system user of this app.
 */
export function createAuth(options: AuthOptions): {
  routes: Hono;
  authorize: <A extends Allowed>(...allowed: A) => MiddlewareHandler<{ Variables: { who: Who<A> } }>;
  requireSignIn: MiddlewareHandler;
  fetchAsSystemUser: Auth["fetchAsSystemUser"];
} {
  const auth = new Auth(options);
  const routes = new Hono();
  for (const { method, path, answer } of auth.routes) routes.on(method, path, (c) => answer(c.req.raw));
  return {
    routes,
    authorize: <A extends Allowed>(...allowed: A) => {
      const admission = auth.admission(...allowed);
      return async (c, next) => {
        const request = c.req.raw;
        const exception = (refused: RequestRefused) => {
          const res = auth.refuse(request, refused);
          return new HTTPException(res.status as ContentfulStatusCode, { res });
        };
        try {
          c.set("who", await auth.authorize<A>(request, admission, exception));
        } catch (e) {
          if (e instanceof RequestRefused) return auth.refuse(request, e);
          throw e;
        }
        return next();
      };
    },
    fetchAsSystemUser: (...api) => auth.fetchAsSystemUser(...api),
    requireSignIn: async (c, next) => {
      try {
        await auth.requireSignIn(c.req.raw);
      } catch (e) {
        if (e instanceof RequestRefused) return auth.refuse(c.req.raw, e);
        throw e;
      }
      return next();
    },
  };
}
