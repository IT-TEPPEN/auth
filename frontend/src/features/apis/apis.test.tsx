import { screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { renderApp } from "@/test/render";

// The admin screen of the APIs that tokens are issued for (ADR-025).
describe("API screen", () => {
  it("lists the APIs with their scopes and marks the auth app's own", async () => {
    renderApp("/admin/apis", "admin");

    expect(await screen.findByText("認証アプリ（認証アプリ自身）")).toBeTruthy();
    expect(screen.getByText("https://auth.example.com/apis/api-a1b2c3d4")).toBeTruthy();
    expect(screen.getByText("pages:read pages:write")).toBeTruthy();
  });
});
