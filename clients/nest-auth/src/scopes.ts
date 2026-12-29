import type { IncomingMessage } from "node:http";
import {
  type AccessTokens,
  accessTokensFromEnvironment,
  type Caller,
  RequestRefused,
  webRequest,
} from "@teppen/auth-core";
import {
  applyDecorators,
  type CanActivate,
  createParamDecorator,
  type ExecutionContext,
  Injectable,
  UseGuards,
} from "@nestjs/common";
import { Reflector } from "@nestjs/core";
import { refusal } from "./refusal.js";

type Scopes = [string, ...string[]];

const Scopes = Reflector.createDecorator<Scopes>();
const reflector = new Reflector();
const callers = new WeakMap<IncomingMessage, Caller>();

let accessTokens: AccessTokens | undefined; // one for all controllers, with the keys of the auth app it keeps

/** Those of the controller and of the method; null if the operation is not for other apps. */
export function requiredScopes(context: ExecutionContext): Scopes | null {
  const [first, ...more] = [context.getClass(), context.getHandler()].flatMap(
    (target) => reflector.get(Scopes, target) ?? [],
  );
  return first === undefined ? null : [first, ...more];
}

@Injectable()
class ScopesGuard implements CanActivate {
  // When the app starts, after it has read its settings.
  readonly #tokens = (accessTokens ??= accessTokensFromEnvironment());

  async canActivate(context: ExecutionContext): Promise<boolean> {
    const http = context.switchToHttp();
    const scopes = requiredScopes(context);
    if (scopes === null) return false;
    try {
      callers.set(http.getRequest(), await this.#tokens.caller(webRequest(http.getRequest()), scopes));
      return true;
    } catch (e) {
      if (e instanceof RequestRefused) throw refusal(e.message, e.response(), http.getResponse());
      throw e;
    }
  }
}

/** Lets in the other apps whose token has all of the scopes, and nobody else. */
export function RequireScopes(scope: string, ...more: string[]): ClassDecorator & MethodDecorator {
  return applyDecorators(Scopes([scope, ...more]), UseGuards(ScopesGuard));
}

/** Who makes a request that RequireScopes let in. */
export const ApiCaller = createParamDecorator((_: unknown, context: ExecutionContext): Caller => {
  const caller = callers.get(context.switchToHttp().getRequest());
  if (caller === undefined) throw new Error("@ApiCaller() は、@RequireScopes を付けた API で使ってください。");
  return caller;
});
