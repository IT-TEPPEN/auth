import axios, { AxiosError, InternalAxiosRequestConfig } from "axios";
import { SWRConfig } from "swr";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";

// Neither may be needed: the settings of the other entry point.
vi.stubEnv("HOST_RESOURCE_APP", undefined);
vi.stubEnv("HOST_AUTH_APP", undefined);

const goTo = vi.hoisted(() => vi.fn());
vi.mock("../src/sso/navigation", async (importOriginal) => {
  const { redirectSignInPage } =
    await importOriginal<typeof import("../src/sso/navigation")>();
  return { redirectSignInPage: vi.fn(redirectSignInPage), goTo };
});

import {
  AuthenticationProvider,
  axiosPrivate,
  DisplayOnlyNotSignedIn,
  DisplayOnlySignedIn,
  redirectSignInPage,
  SwitchBySignedInStatus,
  useAuthentication,
  useSignOut,
} from "../src/sso";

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

// Stands in for the network, under axios.
async function answer(config: InternalAxiosRequestConfig) {
  const name = `${config.method} ${config.url}`;
  asked.push(name);
  const { status, data } = answers[name];
  const res = { status, data, statusText: "", headers: {}, config };
  const isValid = config.validateStatus ?? ((s) => s >= 200 && s < 300);
  if (isValid(status)) return res;
  throw new AxiosError(`${status}`, "", config, null, res);
}

beforeEach(() => {
  asked = [];
  answers = { "get /auth/me": { status: 200, data: USER } };
  axios.defaults.adapter = axiosPrivate.defaults.adapter = answer;
  vi.mocked(redirectSignInPage).mockImplementation(() => {});
});

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
});

function Name() {
  const { user, signedIn, error } = useAuthentication();
  return <p>{error ? "unknown" : signedIn ? user?.name : "nobody"}</p>;
}

function show(children: React.ReactNode) {
  render(
    <SWRConfig value={{ provider: () => new Map(), errorRetryCount: 0, focusThrottleInterval: 0, dedupingInterval: 0 }}>
      <AuthenticationProvider>{children}</AuthenticationProvider>
    </SWRConfig>
  );
}

const parts = (
  <>
    <Name />
    <SwitchBySignedInStatus signedIn="switch:in" notSignedIn="switch:out" />
    <DisplayOnlySignedIn>only:in</DisplayOnlySignedIn>
    <DisplayOnlyNotSignedIn>only:out</DisplayOnlyNotSignedIn>
  </>
);

it("tells who is signed in", async () => {
  show(parts);
  expect(document.body.textContent).not.toMatch(/switch|only/);

  await screen.findByText("試験 太郎");
  expect(document.body.textContent).toBe("試験 太郎switch:inonly:in");
});

it("tells that nobody is signed in, without going anywhere", async () => {
  answers["get /auth/me"] = { status: 401 };
  show(parts);

  await screen.findByText(/switch:out/);
  expect(document.body.textContent).toBe("nobodyswitch:outonly:out");
  expect(redirectSignInPage).not.toHaveBeenCalled();
});

it("tells when it is not known who is signed in", async () => {
  answers["get /auth/me"] = { status: 503 };
  show(<Name />);

  await screen.findByText("unknown");
});

it("keeps what is on the page while it cannot be told who is signed in", async () => {
  show(parts);
  await screen.findByText("試験 太郎");

  answers["get /auth/me"] = { status: 503 };
  await new Promise((resolve) => setTimeout(resolve, 10));
  fireEvent.focus(window);

  await screen.findByText("unknown");
  expect(document.body.textContent).toBe("unknownswitch:inonly:in");
});

it("goes to the sign-in when the person is signed out", async () => {
  answers["get /auth/me"] = { status: 401 };
  answers["get /api/orders"] = { status: 401 };

  const results = await Promise.allSettled([
    axiosPrivate.get("/api/orders"),
    axiosPrivate.get("/api/orders"),
  ]);

  expect(results.map((r) => r.status)).toEqual(["rejected", "rejected"]);
  expect(redirectSignInPage).toHaveBeenCalled();
  expect(asked.filter((a) => a === "get /auth/me")).toHaveLength(1);
});

it.each([
  ["another 401 of the API", 401, 200],
  ["no permission", 403, 401],
  ["the auth app is down", 401, 503],
])("stays on the page: %s", async (_, api, me) => {
  answers["get /api/orders"] = { status: api };
  answers["get /auth/me"] = { status: me, data: USER };

  await expect(axiosPrivate.get("/api/orders")).rejects.toThrow(`${api}`);
  expect(redirectSignInPage).not.toHaveBeenCalled();
});

it("signs out of the auth app too", async () => {
  const next = "https://auth.example.com/oauth2/logout?id_token_hint=x";
  answers["post /auth/sign-out"] = { status: 200, data: { next_url: next } };
  let signOut = async () => {};
  function Button() {
    signOut = useSignOut().signOut;
    return null;
  }
  render(<Button />);

  await signOut();
  expect(goTo).toHaveBeenCalledWith(next);

  answers["post /auth/sign-out"] = { status: 503 };
  await expect(signOut()).rejects.toThrow("503");
  expect(goTo).toHaveBeenCalledTimes(1);
});

it("needs the provider", () => {
  vi.spyOn(console, "error").mockImplementation(() => {});
  expect(() => render(<Name />)).toThrow("AuthenticationProvider");
});
