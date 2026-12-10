import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { render, waitFor, cleanup } from "@testing-library/react";

const requestRefresh = vi.fn();
const redirect = vi.fn();
const redirectGetNewTokenPage = vi.fn();

vi.mock("../src/request", () => ({ requestRefresh }));
vi.mock("../src/navigation", async (importOriginal) => ({
  ...(await importOriginal<typeof import("../src/navigation")>()),
  redirect,
  redirectGetNewTokenPage,
}));

const { RefreshPage } = await import("../src/refresh-page");

function openRefreshPage(search: string) {
  history.replaceState(null, "", `/refresh${search}`);
  render(<RefreshPage />);
}

describe("RefreshPage", () => {
  beforeEach(() => {
    requestRefresh.mockResolvedValue({});
  });

  afterEach(() => {
    cleanup();
    vi.clearAllMocks();
  });

  it("refreshes and redirects to a same-origin redirect_uri", async () => {
    const back = `${location.origin}/home?x=1`;
    openRefreshPage(
      `?redirect_uri=${encodeURIComponent(back)}&refresh_token=tok`
    );

    await waitFor(() => expect(redirect).toHaveBeenCalledWith(back));
    expect(requestRefresh).toHaveBeenCalledWith("tok");
  });

  it("removes the refresh token from the address bar", async () => {
    openRefreshPage("?redirect_uri=%2Fhome&refresh_token=tok#top");

    expect(location.search).toBe("?redirect_uri=%2Fhome");
    expect(location.hash).toBe("#top");
    await waitFor(() => expect(redirect).toHaveBeenCalled());
  });

  it("does not redirect to another site", async () => {
    openRefreshPage(
      `?redirect_uri=${encodeURIComponent(
        "https://evil.example.com/"
      )}&refresh_token=tok`
    );

    await waitFor(() => expect(redirect).toHaveBeenCalledWith("/"));
  });

  it("asks the auth app for a new token when no token is given", () => {
    openRefreshPage("?redirect_uri=%2Fhome");

    expect(redirectGetNewTokenPage).toHaveBeenCalled();
    expect(requestRefresh).not.toHaveBeenCalled();
  });
});
