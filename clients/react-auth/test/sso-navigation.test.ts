import { afterEach, expect, it, vi } from "vitest";
import { redirectSignInPage } from "../src/sso/navigation";

afterEach(() => vi.unstubAllGlobals());

it.each([
  [undefined, "/orders?page=2#top"],
  ["/", "/"],
  ["items?x=a b", "/items?x=a%20b"],
  ["https://app.example.com/items", "/items"],
])("comes back to the page: %s", (backUrl, returnTo) => {
  const location = { href: "https://app.example.com/orders?page=2#top" };
  vi.stubGlobal("location", location);

  redirectSignInPage(backUrl);

  const url = new URL(location.href, "https://app.example.com");
  expect(url.pathname).toBe("/auth/sign-in");
  expect(url.searchParams.get("return_to")).toBe(returnTo);
});
