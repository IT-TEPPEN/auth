import { act, renderHook } from "@testing-library/react";
import { MemoryRouter, useLocation } from "react-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { useRouter } from "./navigation";

function setup() {
  return renderHook(() => ({ router: useRouter(), location: useLocation() }), {
    wrapper: ({ children }) => <MemoryRouter initialEntries={["/sign-in"]}>{children}</MemoryRouter>,
  });
}

describe("useRouter().push", () => {
  afterEach(() => vi.unstubAllGlobals());

  it("moves inside the app for a path of this site", () => {
    const { result } = setup();

    act(() => result.current.router.push("/admin?tab=1#top"));

    expect(result.current.location.pathname).toBe("/admin");
    expect(result.current.location.search).toBe("?tab=1");
    expect(result.current.location.hash).toBe("#top");
  });

  it("loads another application's URL (redirect_uri) as a new page", () => {
    const assign = vi.fn();
    vi.stubGlobal("location", { ...window.location, href: "http://localhost:3000/get-tokens", origin: "http://localhost:3000", assign });
    const { result } = setup();

    act(() => result.current.router.push("https://app1.example.com/callback?refresh_token=x"));

    expect(assign).toHaveBeenCalledWith("https://app1.example.com/callback?refresh_token=x");
    expect(result.current.location.pathname).toBe("/sign-in");
  });
});
