import { Hono } from "hono";
import { except } from "hono/combine";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { createSignIn, requireScopes, type SessionStore } from "./index.js";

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
    const { routes, requireSignIn } = createSignIn(store);
    const app = new Hono();
    app.use(except("/api/*", requireSignIn));
    app.route("/", routes);
    app.get("/orders", (c) => c.text("orders"));
    app.get("/api/orders", requireScopes("orders:read"), (c) => c.text("orders"));
    return app;
  }

  it("still lets people sign in", async () => {
    expect((await app().request("/orders")).status).toBe(401);
    expect((await app().request("/auth/sign-in")).status).toBe(303);
  });

  it("asks the callers of its API for a token instead", async () => {
    const response = await app().request("/api/orders");

    expect(response.headers.get("WWW-Authenticate")).toBe("Bearer");
  });
});

it("does not start with a part of the settings", () => {
  vi.stubEnv("AUTH_CLIENT_SECRET", "");

  expect(() => createSignIn(store)).toThrow("AUTH_CLIENT_SECRET");
});
