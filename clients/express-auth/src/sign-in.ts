import type { IncomingMessage } from "node:http";
import {
  RequestRefused,
  type SessionStore,
  type SignedInUser,
  SignIn,
  signInSettingsFromEnvironment,
} from "@teppen/auth-core";
import express, { type RequestHandler, type Router } from "express";
import { handler } from "./web.js";

const signedInUsers = new WeakMap<IncomingMessage, SignedInUser>();

/**
 * routes are /auth/sign-in, /auth/callback, /auth/me and /auth/sign-out: app.use(routes).
 * requireSignIn lets in the people who are signed in to this app, and sends who opens a page to sign in.
 */
export function createSignIn(sessionStore: SessionStore): { routes: Router; requireSignIn: RequestHandler } {
  const signIn = new SignIn(signInSettingsFromEnvironment(), sessionStore);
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
  };
}

/** Who makes a request that requireSignIn let in. */
export function getSignedInUser(req: IncomingMessage): SignedInUser {
  const user = signedInUsers.get(req);
  if (user === undefined) throw new Error("getSignedInUser は、requireSignIn を付けた処理の中で使ってください。");
  return user;
}
