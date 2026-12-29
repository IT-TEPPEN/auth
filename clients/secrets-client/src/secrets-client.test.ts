import { createPublicKey, generateKeyPairSync, verify } from "node:crypto";
import { inspect } from "node:util";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { AuthAppUnavailableError, type ItemChoice, SecretsClient, TakeOutRefusedError, type TakenOutSecret, TokenRefusedError } from "./index.js";

const ISSUER = "https://auth.example.com";
const { privateKey, publicKey } = generateKeyPairSync("ec", {
  namedCurve: "P-256",
  privateKeyEncoding: { type: "pkcs8", format: "pem" },
  publicKeyEncoding: { type: "spki", format: "pem" },
});

type Sent = { path: string; headers: Headers; body: string };

/** Stands in for the auth app: a token and a version of the secret that count up. */
class AuthApp {
  readonly sent: Sent[] = [];
  version = 1;
  /** Answers to give, once each, in place of the usual ones. */
  tokenAnswers: (() => Response)[] = [];
  takeOutAnswers: (() => Response)[] = [];
  #tokens = 0;

  readonly fetch: typeof fetch = async (url, init) => {
    const path = String(url).replace(ISSUER, "");
    this.sent.push({ path, headers: new Headers(init?.headers), body: String(init?.body ?? "") });
    expect(init).toMatchObject({ method: "POST", redirect: "error" });
    if (path === "/oauth2/token") {
      return this.tokenAnswers.shift()?.() ?? Response.json({ access_token: `token-${++this.#tokens}`, expires_in: 3600 });
    }
    return this.takeOutAnswers.shift()?.() ?? this.secret();
  };

  secret(): Response {
    return Response.json({
      id: "secret-1",
      kind: "db:postgres",
      attributes: { host: "db1" },
      secrets: { password: `p4ss-${this.version}` },
      version: this.version,
      expires_at: null,
      max_age: 300,
    });
  }

  count(path: string): number {
    return this.sent.filter((s) => s.path === path).length;
  }
}

const problem = (status: number, code: string) => () =>
  Response.json({ status, code, detail: "断りました。", request_id: "req-1" }, { status });

const byId = "/api/v3/secrets/secret-1/take-out";

let app: AuthApp;
let client: SecretsClient;

beforeEach(() => {
  vi.useFakeTimers();
  app = new AuthApp();
  client = new SecretsClient({ issuerUrl: `${ISSUER}/`, appId: "app-1", systemUserId: "sysuser-1", privateKey, fetch: app.fetch });
});

afterEach(() => {
  vi.useRealTimers();
});

describe("takeOut", () => {
  it("takes the secret out with a token for the secrets API that the app's key asks for", async () => {
    const secret = await client.takeOut("secret-1");

    expect(secret).toMatchObject({ id: "secret-1", version: 1, kind: "db:postgres", attributes: { host: "db1" }, expiresAt: null });
    expect(secret.secrets).toEqual({ password: "p4ss-1" });
    const [token, takeOut] = app.sent;
    const form = new URLSearchParams(token?.body);
    expect(form.get("grant_type")).toBe("urn:ietf:params:oauth:grant-type:jwt-bearer");
    expect(form.get("resource")).toBe(`${ISSUER}/apis/api-secrets`);
    const [header = "", claims = "", signature = ""] = (form.get("assertion") ?? "").split(".");
    expect(
      verify(
        "sha256",
        Buffer.from(`${header}.${claims}`),
        { key: createPublicKey(publicKey), dsaEncoding: "ieee-p1363" },
        Buffer.from(signature, "base64url"),
      ),
    ).toBe(true);
    const now = Math.floor(Date.now() / 1000);
    expect(JSON.parse(Buffer.from(claims, "base64url").toString())).toEqual({
      iss: "app-1",
      sub: "sysuser-1",
      aud: ISSUER,
      iat: now,
      exp: now + 60,
    });
    expect(takeOut?.path).toBe(byId);
    expect(takeOut?.headers.get("Authorization")).toBe("Bearer token-1");
  });

  it("chooses the item by a condition, the same one whatever the order of the attributes", async () => {
    await client.takeOut({ kind: "db:postgres", attributes: { host: "db1", database: "pay" } });
    await client.takeOut({ kind: "db:postgres", attributes: { database: "pay", host: "db1" } });

    const takeOuts = app.sent.filter((s) => s.path === "/api/v3/secrets/take-out");
    expect(takeOuts).toHaveLength(1);
    expect(JSON.parse(takeOuts[0]?.body ?? "")).toEqual({ kind: "db:postgres", attributes: { host: "db1", database: "pay" } });
    expect(takeOuts[0]?.headers.get("Content-Type")).toBe("application/json");
  });

  it("keeps the secret for max_age, and the token longer", async () => {
    await client.takeOut("secret-1");
    app.version = 2;
    vi.advanceTimersByTime(299_000);
    expect((await client.takeOut("secret-1")).version).toBe(1);
    vi.advanceTimersByTime(1_000);
    expect((await client.takeOut("secret-1")).version).toBe(2);
    expect(app.count("/oauth2/token")).toBe(1);
  });

  it("gets a new token before the old one expires", async () => {
    await client.takeOut("secret-1");
    vi.advanceTimersByTime(3_540_000);
    await client.takeOut("secret-1");
    expect(app.count("/oauth2/token")).toBe(2);
  });

  it("asks once for callers at the same time", async () => {
    await Promise.all([client.takeOut("secret-1"), client.takeOut("secret-1"), client.takeOut("secret-2")]);
    expect(app.sent.map((s) => s.path).sort()).toEqual([byId, "/api/v3/secrets/secret-2/take-out", "/oauth2/token"]);
  });

  it("renews a refused token once", async () => {
    app.takeOutAnswers = [problem(401, "UTK201")];
    await client.takeOut("secret-1");
    expect(app.sent.at(-1)?.headers.get("Authorization")).toBe("Bearer token-2");

    app.takeOutAnswers = [problem(401, "UTK201"), problem(401, "UTK201")];
    await expect(client.takeOut("secret-3")).rejects.toMatchObject({ status: 401, code: "UTK201" });
    expect(app.takeOutAnswers).toEqual([]);
  });

  it("does not keep an error", async () => {
    app.takeOutAnswers = [problem(403, "USE016")];
    const error: unknown = await client.takeOut("secret-1").catch((e: unknown) => e);
    expect(error).toBeInstanceOf(TakeOutRefusedError);
    expect(error).toMatchObject({ name: "TakeOutRefusedError", status: 403, code: "USE016", requestId: "req-1" });
    expect((await client.takeOut("secret-1")).version).toBe(1);
  });

  it("tells a refused token request from a failure of the auth app", async () => {
    app.tokenAnswers = [() => Response.json({ error: "invalid_grant", error_description: "no" }, { status: 400 })];
    const refused: unknown = await client.takeOut("secret-1").catch((e: unknown) => e);
    expect(refused).toBeInstanceOf(TokenRefusedError);
    expect(refused).toMatchObject({ status: 400, error: "invalid_grant" });

    const failures: (() => Response)[] = [
      problem(500, "UCM000"),
      () => new Response('{"secrets": {"password": "p4ss'),
      () => Response.json({ id: "secret-1", secrets: { password: "p4ss" } }),
      () => {
        throw new TypeError("fetch failed");
      },
    ];
    for (const failure of failures) {
      app.takeOutAnswers = [failure];
      const error: unknown = await client.takeOut("secret-1").catch((e: unknown) => e);
      expect(error).toBeInstanceOf(AuthAppUnavailableError);
      expect(inspect(error)).not.toContain("p4ss");
    }
  });

  it("leaves the secret out when printed", async () => {
    const secret = await client.takeOut("secret-1");
    expect(inspect(secret, { showHidden: true, depth: null })).not.toContain("p4ss");
    expect(JSON.stringify(secret)).not.toContain("p4ss");
  });
});

describe("use", () => {
  const refusal = new Error("password authentication failed");
  const isRefused = (error: unknown) => error === refusal;
  const item: ItemChoice = "secret-1";
  /** Accepts the password of the current version only. */
  const connect = vi.fn(async (secret: TakenOutSecret) => {
    if (secret.secrets.password !== `p4ss-${app.version}`) {
      throw refusal;
    }
    return "connected";
  });

  beforeEach(() => {
    connect.mockClear();
  });

  it("takes the secret out again once it was replaced", async () => {
    await client.takeOut(item);
    app.version = 2;
    expect(await client.use(item, connect, isRefused)).toBe("connected");
    expect(connect).toHaveBeenCalledTimes(2);
  });

  it("does not try the same secret again", async () => {
    const work = vi.fn(() => {
      throw refusal;
    });
    await expect(client.use(item, work, isRefused)).rejects.toBe(refusal);
    expect(work).toHaveBeenCalledTimes(1);
    expect(app.count(byId)).toBe(2);
  });

  it("tries a new secret only once", async () => {
    const work = vi.fn(() => {
      app.version++;
      throw refusal;
    });
    await expect(client.use(item, work, isRefused)).rejects.toBe(refusal);
    expect(work).toHaveBeenCalledTimes(2);
  });

  it("leaves other errors to the caller", async () => {
    const other = new Error("connection refused");
    await expect(client.use(item, () => Promise.reject(other), isRefused)).rejects.toBe(other);
    expect(app.count(byId)).toBe(1);
  });
});

it("refuses a key of another kind", () => {
  const pem = generateKeyPairSync("ed25519").privateKey.export({ type: "pkcs8", format: "pem" }).toString();
  expect(() => new SecretsClient({ issuerUrl: ISSUER, appId: "app-1", systemUserId: "sysuser-1", privateKey: pem })).toThrow("P-256");
});
