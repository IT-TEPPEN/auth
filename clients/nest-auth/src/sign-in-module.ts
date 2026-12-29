import type { IncomingMessage, ServerResponse } from "node:http";
import {
  type OtherApi,
  send,
  type SessionStore,
  SignIn,
  signInSettingsFromEnvironment,
  webRequest,
} from "@teppen/auth-core";
import { type DynamicModule, type FactoryProvider, Inject, Module, type ModuleMetadata } from "@nestjs/common";
import { HttpAdapterHost } from "@nestjs/core";

/**
 * /auth/sign-in, /auth/callback, /auth/me and /auth/sign-out, and what SignInGuard needs. otherApis are
 * those RequireApiToken may name.
 */
@Module({})
export class SignInModule {
  readonly #signIn: SignIn;
  readonly #adapterHost: HttpAdapterHost;

  constructor(@Inject(SignIn) signIn: SignIn, @Inject(HttpAdapterHost) adapterHost: HttpAdapterHost) {
    this.#signIn = signIn;
    this.#adapterHost = adapterHost;
  }

  static forRoot(sessionStore: SessionStore, otherApis: readonly OtherApi[] = []): DynamicModule {
    return SignInModule.forRootAsync({ useFactory: () => sessionStore, otherApis });
  }

  /** For a session store made of the app's providers, such as its database. */
  static forRootAsync(
    store: Pick<ModuleMetadata, "imports"> & Pick<FactoryProvider<SessionStore>, "inject" | "useFactory"> & { otherApis?: readonly OtherApi[] },
  ): DynamicModule {
    const signIn: FactoryProvider<SignIn> = {
      provide: SignIn,
      inject: store.inject ?? [],
      useFactory: async (...args) =>
        new SignIn(signInSettingsFromEnvironment(), await store.useFactory(...args), store.otherApis),
    };
    return { module: SignInModule, global: true, imports: store.imports ?? [], providers: [signIn], exports: [SignIn] };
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
    for (const { method, path, answer } of this.#signIn.routes) {
      httpAdapter[method === "GET" ? "get" : "post"](path, (req: IncomingMessage, res: ServerResponse, next) => {
        answer(webRequest(req))
          .then((response) => send(response, res))
          .catch((e) => next!(e));
      });
    }
  }
}
