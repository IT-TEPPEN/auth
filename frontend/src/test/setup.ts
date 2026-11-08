import "@testing-library/jest-dom/vitest";
import { cleanup } from "@testing-library/react";
import { afterAll, afterEach, beforeAll } from "vitest";
import { resetMockApi, server } from "@/mocks/node";

// The tests talk to the same fake /api as npm run dev:mock (src/mocks).
beforeAll(() => server.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  cleanup();
  server.resetHandlers();
  resetMockApi();
});
afterAll(() => server.close());
