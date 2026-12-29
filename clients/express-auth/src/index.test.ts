import { once } from "node:events";
import type { AddressInfo } from "node:net";
import express5, { type ErrorRequestHandler, type Express } from "express";
import express4 from "express-4";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { createSignIn, getApiToken, getCaller, getSignedInUser, requireScopes, type SessionStore } from "./index.js";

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
  vi.stubEnv("AUTH_API_IDENTIFIER", "https://auth.example.com/apis/api-a1b2c3d4");
});
afterEach(() => vi.unstubAllEnvs());

async function ask(app: Express, path: string, headers: Record<string, string> = {}): Promise<Response> {
  const server = app.listen(0, "127.0.0.1");
  await once(server, "listening");
  try {
    const url = `http://127.0.0.1:${(server.address() as AddressInfo).port}${path}`;
    const response = await fetch(url, { headers, redirect: "manual", signal: AbortSignal.timeout(2_000) });
    await response.clone().arrayBuffer();
    return response;
  } finally {
    server.closeAllConnections();
    server.close();
  }
}

describe.each([
  ["Express 5", express5],
  ["Express 4", express4 as unknown as typeof express5],
])("an app on %s that asks everybody to sign in", (_, express) => {
  function app(sessionStore = store): Express {
    const { routes, requireSignIn } = createSignIn(sessionStore);
    const app = express();
    app.get("/api/orders", requireScopes("orders:read"), (req, res) => void res.json(getCaller(req)));
    app.use((_req, res, next) => {
      res.cookie("theme", "dark");
      next();
    });
    app.use(requireSignIn);
    app.use(routes);
    const orders = express.Router();
    orders.get("/today", (req, res) => void res.json(getSignedInUser(req)));
    app.use("/orders", orders);
    // Express knows it by its four parameters.
    // eslint-disable-next-line @typescript-eslint/no-unused-vars
    app.use(((error: Error, _req, res, _next) => void res.status(500).send(error.message)) as ErrorRequestHandler);
    return app;
  }

  it("still lets people sign in, and keeps the cookies of the app", async () => {
    const response = await ask(app(), "/auth/sign-in");

    expect(response.status).toBe(303);
    expect(response.headers.getSetCookie()).toEqual([
      expect.stringMatching(/^theme=/),
      expect.stringMatching(/^__Host-teppen_auth_/),
    ]);
  });

  it("refuses the others", async () => {
    expect((await ask(app(), "/orders/today")).status).toBe(401);
    expect((await ask(app(), "/no-such-page")).status).toBe(401);
  });

  it("comes back to the page of a router that asks for it", async () => {
    const orders = express.Router();
    orders.use(createSignIn(store).requireSignIn);
    const app = express();
    app.use("/orders", orders);

    const response = await ask(app, "/orders/today?page=2", { Accept: "text/html" });

    expect(response.headers.get("Location")).toBe(
      "https://orders.example.com/auth/sign-in?return_to=%2Forders%2Ftoday%3Fpage%3D2",
    );
  });

  it("asks the callers of its API for a token instead", async () => {
    expect((await ask(app(), "/api/orders")).headers.get("WWW-Authenticate")).toBe("Bearer");
  });

  it("answers an error of the session store itself", async () => {
    const read = () => Promise.reject(new Error("the store is down"));
    const headers = { Cookie: "__Host-teppen_auth_app-3Fq9LmT2=x" };

    const response = await ask(app({ ...store, read }), "/orders/today", headers);

    expect([response.status, await response.text()]).toEqual([500, "the store is down"]);
  });
});

it("tells when nobody was let in", async () => {
  const app = express5();
  const stock = { identifier: "https://auth.example.com/apis/api-stock001", scopes: ["items:read"] };
  const attempts = [getSignedInUser, getCaller, (req: Parameters<typeof getCaller>[0]) => getApiToken(req, stock)];
  app.get("/", (req, res) => {
    for (const attempt of attempts) expect(() => attempt(req)).toThrow("使ってください");
    res.send("told");
  });

  expect(await (await ask(app, "/")).text()).toBe("told");
});

it("does not start with a part of the settings", () => {
  vi.stubEnv("AUTH_CLIENT_SECRET", "");

  expect(() => createSignIn(store)).toThrow("AUTH_CLIENT_SECRET");
});
