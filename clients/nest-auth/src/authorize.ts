import type { IncomingMessage } from "node:http";
import { type Admission, type Allowed, Auth, type Person, RequestRefused, type SystemUser, webRequest } from "@teppen/auth-core";
import {
  applyDecorators,
  type CanActivate,
  createParamDecorator,
  type ExecutionContext,
  Inject,
  Injectable,
  UseGuards,
} from "@nestjs/common";
import { Reflector } from "@nestjs/core";
import { refusal } from "./refusal.js";

const AllowedOf = Reflector.createDecorator<Allowed>();
const reflector = new Reflector();
const identities = new WeakMap<IncomingMessage, Person | SystemUser>();

/** What the method allows, or else its controller; undefined if neither has Authorize. */
export function allowedOf(context: ExecutionContext): Allowed | undefined {
  return reflector.getAllAndOverride(AllowedOf, [context.getHandler(), context.getClass()]);
}

/**
 * Authorize(Person) lets in the people who are signed in to this app; with scopes also those another app
 * calls for, if its token has all of the scopes. SystemUser lets in the system users of other apps.
 * Nobody else gets in. That of a method takes the place of that of its controller.
 */
export function Authorize(...allowed: Allowed): ClassDecorator & MethodDecorator {
  @Injectable()
  class AuthorizeGuard implements CanActivate {
    readonly #auth: Auth;
    // When the app starts, so that it does not start with an API that lets in others than meant.
    readonly #admission: Admission;

    constructor(@Inject(Auth) auth: Auth) {
      this.#auth = auth;
      this.#admission = auth.admission(...allowed);
    }

    async canActivate(context: ExecutionContext): Promise<boolean> {
      if (allowedOf(context) !== allowed) return true; // left to the guard of the method
      const http = context.switchToHttp();
      const request = webRequest(http.getRequest());
      const exception = (refused: RequestRefused) =>
        refusal(refused.message, this.#auth.refuse(request, refused), http.getResponse());
      try {
        identities.set(http.getRequest(), await this.#auth.authorize(request, this.#admission, exception));
        return true;
      } catch (e) {
        throw e instanceof RequestRefused ? exception(e) : e;
      }
    }
  }
  return applyDecorators(AllowedOf(allowed), UseGuards(AuthorizeGuard));
}

/** Who makes a request that Authorize let in: one of those it names. */
export const Who = createParamDecorator((_: unknown, context: ExecutionContext): Person | SystemUser => {
  const who = identities.get(context.switchToHttp().getRequest());
  if (who === undefined) throw new Error("@Who() は、@Authorize を付けた処理で使ってください。");
  return who;
});
