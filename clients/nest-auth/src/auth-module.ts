import type { IncomingMessage, ServerResponse } from "node:http";
import { Auth, type AuthOptions, send, webRequest } from "@teppen/auth-core";
import { type DynamicModule, type FactoryProvider, Inject, Module, type ModuleMetadata } from "@nestjs/common";
import { HttpAdapterHost } from "@nestjs/core";

/**
 * The routes under /auth and /auth-setup, and Auth: what Authorize and SignInGuard need, and
 * fetchAsSystemUser for the providers of the app.
 */
@Module({})
export class AuthModule {
  readonly #auth: Auth;
  readonly #adapterHost: HttpAdapterHost;

  constructor(@Inject(Auth) auth: Auth, @Inject(HttpAdapterHost) adapterHost: HttpAdapterHost) {
    this.#auth = auth;
    this.#adapterHost = adapterHost;
  }

  static forRoot(options: AuthOptions): DynamicModule {
    return AuthModule.forRootAsync({ useFactory: () => options });
  }

  /** For stores made of the app's providers, such as its database. */
  static forRootAsync(
    options: Pick<ModuleMetadata, "imports"> & Pick<FactoryProvider<AuthOptions>, "inject" | "useFactory">,
  ): DynamicModule {
    const auth: FactoryProvider<Auth> = {
      provide: Auth,
      inject: options.inject ?? [],
      useFactory: async (...args) => new Auth(await options.useFactory(...args)),
    };
    return { module: AuthModule, global: true, imports: options.imports ?? [], providers: [auth], exports: [Auth] };
  }

  /**
   * Nest.js calls it before it adds the controllers. Not a controller: these are right under the URL of
   * the app, whatever its global prefix, guards and interceptors.
   */
  configure(): void {
    const { httpAdapter } = this.#adapterHost;
    if (httpAdapter.getType() !== "express") {
      throw new Error("@teppen/nest-auth は、Express で動く Nest.js だけで使えます。");
    }
    for (const { method, path, answer } of this.#auth.routes) {
      httpAdapter[method === "GET" ? "get" : "post"](path, (req: IncomingMessage, res: ServerResponse, next) => {
        answer(webRequest(req))
          .then((response) => send(response, res))
          .catch((e) => next!(e));
      });
    }
  }
}
