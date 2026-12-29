import { type Allowed, Auth, type AuthOptions, RequestRefused, send, webRequest, type Who } from "@teppen/auth-core";
import express, { type NextFunction, type Request, type RequestHandler, type Response, type Router } from "express";

/** A handler of Express that is told who makes the request. */
export type HandlerFor<W> = (who: W, req: Request, res: Response, next: NextFunction) => unknown;

/**
 * routes are those under /auth and /auth-setup: app.use(routes).
 * authorize(Person)(handler) lets in the people who are signed in to this app; with scopes also those
 * another app calls for, if its token has all of the scopes. SystemUser lets in the system users of
 * other apps. Nobody else gets in.
 * requireSignIn lets nobody in without signing in, and sends who opens a page to sign in.
 * fetchAsSystemUser(identifier of an API) is fetch for that API, as a system user of this app.
 */
export function createAuth(options: AuthOptions): {
  routes: Router;
  authorize: <A extends Allowed>(...allowed: A) => (handler: HandlerFor<Who<A>>) => RequestHandler;
  requireSignIn: RequestHandler;
  fetchAsSystemUser: Auth["fetchAsSystemUser"];
} {
  const auth = new Auth(options);

  /** Answers what handle refuses; other errors go on to the app's. */
  const guarded =
    (handle: (...args: Parameters<RequestHandler>) => Promise<unknown>): RequestHandler =>
    (req, res, next) => {
      // Express 4 does not wait for a promise: an error has to be given to next.
      handle(req, res, next)
        .catch((e: unknown) => {
          if (!(e instanceof RequestRefused) || res.headersSent) throw e;
          return send(auth.refuse(webRequest(req), e), res);
        })
        .catch(next);
    };

  const routes = express.Router();
  for (const { method, path, answer } of auth.routes) {
    const handler = guarded(async (req, res) => send(await answer(webRequest(req)), res));
    routes[method === "GET" ? "get" : "post"](path, handler);
  }
  return {
    routes,
    authorize: <A extends Allowed>(...allowed: A) => {
      const admission = auth.admission(...allowed);
      return (handler) =>
        guarded(async (req, res, next) => {
          const who = await auth.authorize<A>(webRequest(req), admission, (refused) => refused);
          await handler(who, req, res, next);
        });
    },
    fetchAsSystemUser: (...api) => auth.fetchAsSystemUser(...api),
    requireSignIn: guarded(async (req, _res, next) => {
      await auth.requireSignIn(webRequest(req));
      next();
    }),
  };
}
