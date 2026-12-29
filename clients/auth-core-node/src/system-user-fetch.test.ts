import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { fetchWith } from "./system-user-fetch.js";
import { SystemUserToken } from "./system-user-tokens.js";

// That the auth app gives the tokens is tested through the frameworks in clients/contract.
const URL_OF_API = "https://stock.example.com/items";
const issue = vi.fn(async () => ({ token: `token-${issue.mock.calls.length}`, expiresIn: 3600 }));
let calls: { url: string; authorization: string | null; body: string }[];
let answers: Response[];
let token: SystemUserToken;
const call: typeof fetch = (...args) => fetchWith(() => token)(...args);

beforeEach(() => {
  vi.useFakeTimers({ toFake: ["performance"] });
  issue.mockClear();
  token = new SystemUserToken(issue);
  calls = [];
  answers = [];
  vi.stubGlobal("fetch", async (request: Request) => {
    calls.push({ url: request.url, authorization: request.headers.get("Authorization"), body: await request.text() });
    return answers.shift() ?? new Response("ok");
  });
});
afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

const tokensSent = () => calls.map(({ authorization }) => authorization);

it("uses one token until just before it expires", async () => {
  await Promise.all([call(URL_OF_API), call(URL_OF_API)]);
  vi.advanceTimersByTime((3600 - 61) * 1000);
  await call(URL_OF_API);
  vi.advanceTimersByTime(1000);
  await Promise.all([call(URL_OF_API), call(URL_OF_API)]);

  expect(tokensSent()).toEqual([1, 1, 1, 2, 2].map((n) => `Bearer token-${n}`));
});

it.each([
  ["a text", () => "new"],
  ["a stream", () => new Blob(["new"]).stream()],
])("sends the same request, with %s, again with a new token", async (_, body) => {
  answers = [new Response(null, { status: 401 })];

  const response = await call(URL_OF_API, { method: "POST", body: body(), duplex: "half" } as RequestInit);

  expect(response.status).toBe(200);
  expect(calls.map((c) => c.body)).toEqual(["new", "new"]);
  expect(tokensSent()).toEqual(["Bearer token-1", "Bearer token-2"]);
});

it("gets one new token for all that were refused", async () => {
  answers = [1, 2].map(() => new Response(null, { status: 401 }));

  await Promise.all([call(URL_OF_API), call(URL_OF_API)]);

  expect(issue).toHaveBeenCalledTimes(2);
});

it("gives up after one more try", async () => {
  answers = [1, 2].map(() => new Response(null, { status: 401 }));

  expect((await call(URL_OF_API)).status).toBe(401);
  expect(calls).toHaveLength(2);
});

it("takes the refusal of another host for no word on the token", async () => {
  const elsewhere = new Response(null, { status: 401 });
  Object.defineProperties(elsewhere, { redirected: { value: true }, url: { value: "https://elsewhere.example.org/" } });
  answers = [elsewhere];

  expect(await call(URL_OF_API)).toBe(elsewhere);
  expect(issue).toHaveBeenCalledOnce();
});

it("sends nothing without a token, and asks again the next time", async () => {
  issue.mockRejectedValueOnce(new Error("not approved"));

  await expect(call(URL_OF_API)).rejects.toThrow("not approved");
  expect(calls).toEqual([]);
  expect((await call(URL_OF_API)).status).toBe(200);
});
