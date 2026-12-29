import { Hono } from "hono";
import { except } from "hono/combine";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { createAuth, Person, type SessionStore, SystemUser } from "./index.js";

// What the contract (clients/contract) leaves to each framework: how an app puts the parts together.
const store: SessionStore = {
  read: async () => null,
  add: async () => {},
  replace: async () => false,
  delete: async () => {},
};

beforeEach(() => {
  vi.stubEnv("AUTH_ISSUER_URL", "https://auth.example.com");
  vi.stubEnv("AUTH_APP_ID", "app-3Fq9LmT2");
  vi.stubEnv("AUTH_CLIENT_SECRET", "secret");
  vi.stubEnv("AUTH_APP_URL", "https://orders.example.com");
});
afterEach(() => vi.unstubAllEnvs());

describe("an app that asks everybody to sign in", () => {
  function app(): Hono {
    vi.stubEnv("AUTH_API_IDENTIFIER", "https://auth.example.com/apis/api-a1b2c3d4");
    const { routes, requireSignIn, authorize } = createAuth({ sessionStore: store });
    const app = new Hono();
    app.use(except("/api/*", requireSignIn));
    app.route("/", routes);
    app.get("/orders", (c) => c.text("orders"));
    app.get("/api/orders", authorize(Person, { scopes: ["orders:read"] }), (c) => c.text("orders"));
    return app;
  }

  it("still lets people sign in", async () => {
    expect((await app().request("/orders")).status).toBe(401);
    expect((await app().request("/auth/sign-in")).status).toBe(303);
  });

  it("asks the callers of its API for a token instead", async () => {
    const response = await app().request("/api/orders");

    expect(response.status).toBe(401);
    const withToken = await app().request("/api/orders", { headers: { Authorization: "Bearer x" } });
    expect(withToken.headers.get("WWW-Authenticate")).toBe('Bearer error="invalid_token"');
  });
});

it("does not start with a part of the settings", () => {
  vi.stubEnv("AUTH_CLIENT_SECRET", "");

  expect(() => createAuth({ sessionStore: store })).toThrow("AUTH_CLIENT_SECRET");
});

it("does not start with an API that needs settings the app has not", () => {
  const { authorize } = createAuth({});

  expect(() => authorize(Person)).toThrow("sessionStore");
  expect(() => authorize(SystemUser, { scopes: ["orders:read"] })).toThrow("AUTH_API_IDENTIFIER");
});

it("tells what is missing to call as a system user only when it is used", async () => {
  vi.stubEnv("AUTH_SYSTEM_USER_ID", "");
  const stock = "https://auth.example.com/apis/api-stock001";
  const keyStore = { read: async () => null, write: async () => {} };

  await expect(createAuth({}).fetchAsSystemUser(stock)("https://stock.example.com")).rejects.toThrow("keyStore");
  await expect(createAuth({ keyStore }).fetchAsSystemUser(stock)("https://stock.example.com")).rejects.toThrow(
    "AUTH_SYSTEM_USER_ID",
  );
});
