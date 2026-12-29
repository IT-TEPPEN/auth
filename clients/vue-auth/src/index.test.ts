// @vitest-environment jsdom
import axios, { AxiosError, type InternalAxiosRequestConfig } from "axios";
import { type App, createApp, h, nextTick } from "vue";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import {
  type Authentication,
  axiosPrivate,
  createAuthentication,
  redirectSignInPage,
  useAuthentication,
} from "./index.js";

const USER = {
  id: 12,
  email: "taro@example.com",
  name: "試験 太郎",
  last_name: "試験",
  first_name: "太郎",
  employee_num: "00000000012",
  phs_number: null,
  organizations: null,
};

let answers: Record<string, { status: number; data?: unknown }>;
let asked: string[];
let app: App | undefined;
let page: { href: string };

// Stands in for the network, under axios.
async function answer(config: InternalAxiosRequestConfig) {
  const name = `${config.method} ${config.url}`;
  asked.push(name);
  const { status, data } = answers[name]!;
  const res = { status, data, statusText: "", headers: {}, config };
  const isValid = config.validateStatus ?? ((s: number) => s >= 200 && s < 300);
  if (isValid(status)) return res;
  throw new AxiosError(`${status}`, "", config, null, res);
}

beforeEach(() => {
  vi.useFakeTimers();
  asked = [];
  answers = { "get /auth/me": { status: 200, data: USER } };
  axios.defaults.adapter = axiosPrivate.defaults.adapter = answer;
  page = { href: "https://app.example.com/orders?page=2#top" };
  vi.stubGlobal("location", page);
});

afterEach(() => {
  app?.unmount();
  app = undefined;
  vi.unstubAllGlobals();
  vi.useRealTimers();
});

let authentication: Authentication;

function show(): Element {
  const root = document.createElement("div");
  app = createApp({
    setup() {
      authentication = useAuthentication();
      const { user, signedIn, isLoading, error } = authentication;
      const status = () => (isLoading.value ? "loading" : signedIn.value ? "in" : "out");
      return () => h("p", `${status()} ${user.value?.name ?? "nobody"} ${error.value ? "unknown" : "known"}`);
    },
  });
  app.use(createAuthentication());
  app.mount(root);
  return root;
}

async function settle(): Promise<void> {
  await vi.advanceTimersByTimeAsync(0);
  await nextTick();
}

async function comeBackAfter(milliseconds: number): Promise<void> {
  await vi.advanceTimersByTimeAsync(milliseconds);
  window.dispatchEvent(new Event("focus"));
  document.dispatchEvent(new Event("visibilitychange"));
  await settle();
}

it("tells who is signed in", async () => {
  const root = show();
  expect(root.textContent).toBe("loading nobody known");

  await settle();
  expect(root.textContent).toBe("in 試験 太郎 known");
});

it("tells that nobody is signed in, without going anywhere", async () => {
  answers["get /auth/me"] = { status: 401 };
  const { href } = page;
  const root = show();

  await settle();
  expect(root.textContent).toBe("out nobody known");
  expect(page.href).toBe(href);
});

it("asks again when the person comes back to the page", async () => {
  const root = show();
  await settle();

  await comeBackAfter(4_000);
  expect(asked).toHaveLength(1);

  answers["get /auth/me"] = { status: 401 };
  await comeBackAfter(1_000);
  expect(asked).toHaveLength(2);
  expect(root.textContent).toBe("out nobody known");

  app!.unmount();
  app = undefined;
  await comeBackAfter(60_000);
  expect(asked).toHaveLength(2);
});

it("keeps what is on the page while it cannot be told who is signed in", async () => {
  const root = show();
  await settle();

  answers["get /auth/me"] = { status: 503 };
  await comeBackAfter(60_000);
  expect(root.textContent).toBe("in 試験 太郎 unknown");

  answers["get /auth/me"] = { status: 200, data: USER };
  await comeBackAfter(60_000);
  expect(root.textContent).toBe("in 試験 太郎 known");
});

it("lets nobody in when it was never known who is signed in", async () => {
  answers["get /auth/me"] = { status: 503 };
  const root = show();

  await settle();
  expect(root.textContent).toBe("out nobody unknown");
});

it("goes to the sign-in when the person is signed out", async () => {
  answers["get /auth/me"] = answers["get /api/orders"] = { status: 401 };

  const results = await Promise.allSettled([axiosPrivate.get("/api/orders"), axiosPrivate.get("/api/orders")]);

  expect(results.map((r) => r.status)).toEqual(["rejected", "rejected"]);
  expect(page.href).toBe("/auth/sign-in?return_to=%2Forders%3Fpage%3D2%23top");
  expect(asked.filter((a) => a === "get /auth/me")).toHaveLength(1);
});

it.each([
  ["another 401 of the API", 401, 200],
  ["no permission", 403, 401],
  ["the auth app is down", 401, 503],
])("stays on the page: %s", async (_, api, me) => {
  answers["get /api/orders"] = { status: api };
  answers["get /auth/me"] = { status: me, data: USER };
  const { href } = page;

  await expect(axiosPrivate.get("/api/orders")).rejects.toThrow(`${api}`);
  expect(page.href).toBe(href);
});

it.each([
  ["/", "/"],
  ["items?x=a b", "/items?x=a%20b"],
  ["https://app.example.com/items", "/items"],
])("comes back to another page of the app: %s", (backUrl, returnTo) => {
  redirectSignInPage(backUrl);

  expect(new URL(page.href, "https://app.example.com").searchParams.get("return_to")).toBe(returnTo);
});

it("signs out of the auth app too", async () => {
  const next = "https://auth.example.com/oauth2/logout?id_token_hint=x";
  answers["post /auth/sign-out"] = { status: 503 };
  show();
  const { href } = page;

  await expect(authentication.signOut()).rejects.toThrow("503");
  expect(page.href).toBe(href);

  answers["post /auth/sign-out"] = { status: 200, data: { next_url: next } };
  await authentication.signOut();
  expect(page.href).toBe(next);
});

it("needs the plugin", () => {
  const app = createApp({ setup: () => useAuthentication() && (() => null) });
  app.config.warnHandler = () => {};

  expect(() => app.mount(document.createElement("div"))).toThrow("createAuthentication");
});
