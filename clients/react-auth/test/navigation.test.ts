import { describe, expect, it } from "vitest";
import { getSafeRedirectUrl } from "../src/navigation";

describe("getSafeRedirectUrl", () => {
  const origin = location.origin;

  it("allows URLs on the same origin", () => {
    expect(getSafeRedirectUrl(`${origin}/page?a=1#x`)).toBe(
      `${origin}/page?a=1#x`
    );
  });

  it("allows relative paths", () => {
    expect(getSafeRedirectUrl("/page")).toBe(`${origin}/page`);
  });

  it.each([
    "https://evil.example.com/",
    "//evil.example.com/",
    "javascript:alert(1)",
    "data:text/html,hi",
  ])("rejects %s", (url) => {
    expect(getSafeRedirectUrl(url)).toBeNull();
  });

  it("returns null for empty values", () => {
    expect(getSafeRedirectUrl(null)).toBeNull();
    expect(getSafeRedirectUrl("")).toBeNull();
  });
});
