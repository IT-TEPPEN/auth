import type { IncomingMessage } from "node:http";
import { type OtherApi, RequestRefused, SignIn, webRequest } from "@teppen/auth-core";
import {
  type CanActivate,
  createParamDecorator,
  type ExecutionContext,
  Inject,
  Injectable,
  UseGuards,
} from "@nestjs/common";
import { refusal } from "./refusal.js";

const apiTokens = new WeakMap<IncomingMessage, Map<OtherApi, string>>();

/**
 * Lets in the people who are signed in to this app and for whom it may call api, one of the otherApis of
 * SignInModule.
 */
export function RequireApiToken(api: OtherApi): ClassDecorator & MethodDecorator {
  @Injectable()
  class ApiTokenGuard implements CanActivate {
    readonly #signIn: SignIn;

    constructor(@Inject(SignIn) signIn: SignIn) {
      this.#signIn = signIn;
    }

    async canActivate(context: ExecutionContext): Promise<boolean> {
      const http = context.switchToHttp();
      const req = http.getRequest<IncomingMessage>();
      const request = webRequest(http.getRequest());
      try {
        const token = await this.#signIn.apiToken(request, api);
        apiTokens.set(req, new Map(apiTokens.get(req)).set(api, token));
        return true;
      } catch (e) {
        if (e instanceof RequestRefused) throw refusal(e.message, this.#signIn.refuse(request, e), http.getResponse());
        throw e;
      }
    }
  }
  return UseGuards(ApiTokenGuard);
}

/** The token to call the API with as the person who makes the request, which RequireApiToken let in. */
export const ApiToken = createParamDecorator((api: OtherApi, context: ExecutionContext): string => {
  const token = apiTokens.get(context.switchToHttp().getRequest())?.get(api);
  if (token === undefined) throw new Error("@ApiToken は、同じ API の @RequireApiToken を付けた処理で使ってください。");
  return token;
});
