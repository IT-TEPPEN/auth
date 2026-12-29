import { Auth, RequestRefused, webRequest } from "@teppen/auth-core";
import { type CanActivate, type ExecutionContext, Inject, Injectable } from "@nestjs/common";
import { allowedOf } from "./authorize.js";
import { refusal } from "./refusal.js";

/**
 * Lets nobody in without signing in, and sends who opens a page to sign in. What has Authorize decides
 * itself whom it lets in.
 */
@Injectable()
export class SignInGuard implements CanActivate {
  readonly #auth: Auth;

  constructor(@Inject(Auth) auth: Auth) {
    this.#auth = auth;
  }

  async canActivate(context: ExecutionContext): Promise<boolean> {
    if (allowedOf(context) !== undefined) return true;
    const http = context.switchToHttp();
    const request = webRequest(http.getRequest());
    try {
      await this.#auth.requireSignIn(request);
      return true;
    } catch (e) {
      if (e instanceof RequestRefused) throw refusal(e.message, this.#auth.refuse(request, e), http.getResponse());
      throw e;
    }
  }
}
