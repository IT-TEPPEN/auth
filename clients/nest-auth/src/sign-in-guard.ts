import type { IncomingMessage } from "node:http";
import { RequestRefused, type SignedInUser, SignIn, webRequest } from "@teppen/auth-core";
import { type CanActivate, createParamDecorator, type ExecutionContext, Inject, Injectable } from "@nestjs/common";
import { refusal } from "./refusal.js";
import { requiredScopes } from "./scopes.js";

const signedInUsers = new WeakMap<IncomingMessage, SignedInUser>();

/**
 * Lets in the people who are signed in to this app, and sends who opens a page to sign in. The API for
 * other apps (RequireScopes) is left to their tokens.
 */
@Injectable()
export class SignInGuard implements CanActivate {
  readonly #signIn: SignIn;

  constructor(@Inject(SignIn) signIn: SignIn) {
    this.#signIn = signIn;
  }

  async canActivate(context: ExecutionContext): Promise<boolean> {
    if (requiredScopes(context) !== null) return true;
    const http = context.switchToHttp();
    const request = webRequest(http.getRequest());
    try {
      signedInUsers.set(http.getRequest(), await this.#signIn.signedInUser(request));
      return true;
    } catch (e) {
      if (e instanceof RequestRefused) throw refusal(e.message, this.#signIn.refuse(request, e), http.getResponse());
      throw e;
    }
  }
}

/** Who makes a request that SignInGuard let in. */
export const User = createParamDecorator((_: unknown, context: ExecutionContext): SignedInUser => {
  const user = signedInUsers.get(context.switchToHttp().getRequest());
  if (user === undefined) throw new Error("@User() は、SignInGuard を付けた処理で使ってください。");
  return user;
});
