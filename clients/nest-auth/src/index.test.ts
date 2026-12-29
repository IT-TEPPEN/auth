import "reflect-metadata";
import type { AddressInfo } from "node:net";
import { Controller, Get, type INestApplication, Module, type ModuleMetadata, type Type } from "@nestjs/common";
import { APP_GUARD, NestFactory } from "@nestjs/core";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  Authorize,
  type AuthOptions,
  AuthModule,
  Person,
  type SessionStore,
  SignInGuard,
  SystemUser,
  Who,
} from "./index.js";

// What the contract (clients/contract) leaves to each framework: how an app puts the parts together.
const store: SessionStore = {
  read: async () => null,
  add: async () => {},
  replace: async () => false,
  delete: async () => {},
};

let app: INestApplication | undefined;

beforeEach(() => {
  vi.stubEnv("AUTH_ISSUER_URL", "https://auth.example.com");
  vi.stubEnv("AUTH_APP_ID", "app-3Fq9LmT2");
  vi.stubEnv("AUTH_CLIENT_SECRET", "secret");
  vi.stubEnv("AUTH_APP_URL", "https://orders.example.com");
  vi.stubEnv("AUTH_API_IDENTIFIER", "https://auth.example.com/apis/api-a1b2c3d4");
});
afterEach(async () => {
  await app?.close();
  app = undefined;
  vi.unstubAllEnvs();
});

function moduleOf(metadata: ModuleMetadata): Type {
  @Module(metadata)
  class AppModule {}
  return AppModule;
}

async function start(metadata: ModuleMetadata, prefix = ""): Promise<void> {
  app = await NestFactory.create(moduleOf(metadata), { logger: false, abortOnError: false });
  app.setGlobalPrefix(prefix);
  await app.listen(0, "127.0.0.1");
}

function ask(path: string, headers: Record<string, string> = {}): Promise<Response> {
  const { port } = app!.getHttpServer().address() as AddressInfo;
  return fetch(`http://127.0.0.1:${port}${path}`, { headers, redirect: "manual" });
}

@Controller("orders")
class OrdersController {
  @Get()
  @Authorize(Person)
  read(@Who() who: Person) {
    return who;
  }

  @Get("help")
  help() {
    return "help";
  }

  @Get("export")
  @Authorize(SystemUser, { scopes: ["orders:read"] })
  export(@Who() who: SystemUser) {
    return who;
  }
}

describe("an app that asks everybody to sign in", () => {
  const everybody = { provide: APP_GUARD, useClass: SignInGuard };

  beforeEach(async () => {
    const imports = [AuthModule.forRoot({ sessionStore: store })];
    await start({ imports, controllers: [OrdersController], providers: [everybody] }, "v1");
  });

  it("still lets people sign in, right under its URL", async () => {
    expect((await ask("/auth/sign-in")).status).toBe(303);
  });

  it("refuses what has no Authorize too", async () => {
    expect((await ask("/v1/orders/help")).status).toBe(401);
  });

  it("refuses the others with an exception of Nest.js", async () => {
    const response = await ask("/v1/orders");

    expect([response.status, await response.json()]).toEqual([
      401,
      { statusCode: 401, message: "サインインしていません。" },
    ]);
  });

  it("sends who opens a page to sign in", async () => {
    const response = await ask("/v1/orders?page=2", { Accept: "text/html" });

    expect([response.status, response.headers.get("Location")]).toEqual([
      303,
      "https://orders.example.com/auth/sign-in?return_to=%2Fv1%2Forders%3Fpage%3D2",
    ]);
  });

  it("asks the callers of its API for a token instead", async () => {
    expect((await ask("/v1/orders/export")).headers.get("WWW-Authenticate")).toBe("Bearer");
  });
});

it("takes a session store made of the app's providers", async () => {
  const read = vi.fn(async () => null);
  const DATABASE = "database";
  const database = moduleOf({
    providers: [{ provide: DATABASE, useValue: { ...store, read } }],
    exports: [DATABASE],
  });
  const signIn = AuthModule.forRootAsync({
    imports: [database],
    inject: [DATABASE],
    useFactory: (sessionStore: SessionStore): AuthOptions => ({ sessionStore }),
  });
  await start({ imports: [signIn] });

  expect((await ask("/auth/me", { Cookie: "__Host-teppen_auth_app-3Fq9LmT2=x" })).status).toBe(401);
  expect(read).toHaveBeenCalledOnce();
});

it("answers an error of the session store itself", async () => {
  const read = () => Promise.reject(new Error("the store is down"));
  await start({ imports: [AuthModule.forRoot({ sessionStore: { ...store, read } })] });

  expect((await ask("/auth/me", { Cookie: "__Host-teppen_auth_app-3Fq9LmT2=x" })).status).toBe(500);
});

it("lets in whom the method names, and not whom its controller does", async () => {
  @Controller("orders")
  @Authorize(Person, { scopes: ["orders:read"] })
  class ApiController {
    @Get()
    @Authorize(SystemUser, { scopes: ["orders:write"] })
    read(@Who() who: SystemUser) {
      return who;
    }

    @Get("mine")
    mine(@Who() who: Person) {
      return who;
    }
  }
  await start({ imports: [AuthModule.forRoot({ sessionStore: store })], controllers: [ApiController] });

  // For a system user a sign-in is no way in; for a person it is.
  expect((await ask("/orders")).headers.get("WWW-Authenticate")).toBe("Bearer");
  expect((await ask("/orders/mine")).headers.get("WWW-Authenticate")).toBeNull();
});

it("tells nobody's name without Authorize", async () => {
  @Controller()
  class OpenController {
    @Get("who")
    who(@Who() who: Person) {
      return who;
    }
  }
  await start({ controllers: [OpenController] });

  expect((await ask("/who")).status).toBe(500);
});

it("does not start with an API that needs settings the app has not", async () => {
  @Controller()
  @Authorize(Person)
  class PagesController {}

  await expect(start({ imports: [AuthModule.forRoot({})], controllers: [PagesController] })).rejects.toThrow(
    "sessionStore",
  );
});

it("does not start with a part of the settings", async () => {
  vi.stubEnv("AUTH_CLIENT_SECRET", "");

  await expect(start({ imports: [AuthModule.forRoot({ sessionStore: store })] })).rejects.toThrow("AUTH_CLIENT_SECRET");
});
