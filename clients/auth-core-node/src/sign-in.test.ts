import { describe, expect, it } from "vitest";
import type { SessionStore } from "./session-store.js";
import { SignIn } from "./sign-in.js";

// How people sign in is tested through the frameworks in clients/contract. This is what it cannot
// reach there: it runs on http.
const store: SessionStore = {
  read: async () => null,
  add: async () => {},
  replace: async () => false,
  delete: async () => {},
};
const settings = {
  issuerUrl: "https://auth.example.com",
  appId: "app-3Fq9LmT2",
  clientSecret: "secret",
  appUrl: "https://orders.example.com",
};

function answer(signIn: SignIn, path: string, request: RequestInit = {}): Promise<Response> {
  const { method = "GET" } = request;
  const route = signIn.routes.find((r) => r.path === path.split("?")[0] && r.method === method);
  return route!.answer(new Request(`https://orders.example.com${path}`, request));
}

describe("an app on https", () => {
  it("keeps its cookies to itself", async () => {
    const response = await answer(new SignIn(settings, store), "/auth/sign-in");

    expect(response.headers.get("Set-Cookie")).toMatch(
      /^__Host-teppen_auth_app-3Fq9LmT2_[\w-]{16}=[\w-]+; Max-Age=600; Path=\/; HttpOnly; SameSite=Lax; Secure$/,
    );
  });

  it("asks the auth app with PKCE, a state and a nonce", async () => {
    const response = await answer(new SignIn(settings, store), "/auth/sign-in");
    const url = new URL(response.headers.get("Location")!);

    expect(url.origin + url.pathname).toBe("https://auth.example.com/oauth2/authorize");
    expect(Object.fromEntries(url.searchParams)).toMatchObject({
      response_type: "code",
      client_id: "app-3Fq9LmT2",
      redirect_uri: "https://orders.example.com/auth/callback",
      code_challenge_method: "S256",
      state: expect.stringMatching(/^[\w-]{43}$/),
      nonce: expect.stringMatching(/^[\w-]{43}$/),
    });
  });
});

describe("the URL of the app", () => {
  it.each(["orders.example.com", "https://orders.example.com/", "ftp://orders.example.com", "https://x/?a=1", "", "/"])(
    "is not %j",
    (appUrl) => {
      expect(() => new SignIn({ ...settings, appUrl }, store)).toThrow("AUTH_APP_URL");
    },
  );

  it("is compared with the Origin as browsers write it", async () => {
    const signIn = new SignIn({ ...settings, appUrl: "https://Orders.example.com:443" }, store);
    const signOut = (origin: string) =>
      answer(signIn, "/auth/sign-out", { method: "POST", headers: { Origin: origin } });

    expect((await signOut("https://orders.example.com")).status).toBe(200);
    expect((await signOut("https://other.example.com")).status).toBe(403);
  });
});
