import type { IncomingMessage } from "node:http";
import {
  type OtherApi,
  RequestRefused,
  type SessionStore,
  type SignedInUser,
  SignIn,
  signInSettingsFromEnvironment,
} from "@teppen/auth-core";
import express, { type RequestHandler, type Router } from "express";
import { handler } from "./web.js";

const signedInUsers = new WeakMap<IncomingMessage, SignedInUser>();
const apiTokens = new WeakMap<IncomingMessage, Map<OtherApi, string>>();

/**
 * routes are /auth/sign-in, /auth/callback, /auth/me and /auth/sign-out: app.use(routes).
 * requireSignIn lets in the people who are signed in to this app, and sends who opens a page to sign in.
 * requireApiToken(api) lets in those for whom the app may call api, one of otherApis, too.
 */
export function createSignIn(
  sessionStore: SessionStore,
  otherApis: readonly OtherApi[] = [],
): { routes: Router; requireSignIn: RequestHandler; requireApiToken: (api: OtherApi) => RequestHandler } {
  const signIn = new SignIn(signInSettingsFromEnvironment(), sessionStore, otherApis);
  const routes = express.Router();
  for (const { method, path, answer } of signIn.routes) {
    routes[method === "GET" ? "get" : "post"](path, handler(answer));
  }
  return {
    routes,
    requireSignIn: handler(async (request, req) => {
      if (signIn.isToSignIn(request)) return null;
      try {
        signedInUsers.set(req, await signIn.signedInUser(request));
        return null;
      } catch (e) {
        if (e instanceof RequestRefused) return signIn.refuse(request, e);
        throw e;
      }
    }),
    requireApiToken: (api) =>
      handler(async (request, req) => {
        try {
          const token = await signIn.apiToken(request, api);
          apiTokens.set(req, new Map(apiTokens.get(req)).set(api, token));
          return null;
        } catch (e) {
          if (e instanceof RequestRefused) return signIn.refuse(request, e);
          throw e;
        }
      }),
  };
}

/** The token to call api with as the person who makes the request, which requireApiToken(api) let in. */
export function getApiToken(req: IncomingMessage, api: OtherApi): string {
  const token = apiTokens.get(req)?.get(api);
  if (token === undefined) throw new Error("getApiToken は、requireApiToken を付けた処理の中で使ってください。");
  return token;
}

/** Who makes a request that requireSignIn let in. */
export function getSignedInUser(req: IncomingMessage): SignedInUser {
  const user = signedInUsers.get(req);
  if (user === undefined) throw new Error("getSignedInUser は、requireSignIn を付けた処理の中で使ってください。");
  return user;
}
