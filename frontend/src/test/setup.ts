import "@testing-library/jest-dom/vitest";
import { cleanup } from "@testing-library/react";
import { afterAll, afterEach, beforeAll, vi } from "vitest";
import { resetMockApi, server } from "@/mocks/node";

// jsdom has no layout; the table of @teppen/react-ui scrolls the clicked cell into view.
Element.prototype.scrollIntoView ??= () => {};

// The tests talk to the same fake /api as npm run dev:mock (src/mocks).
beforeAll(() => server.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  cleanup();
  server.resetHandlers();
  resetMockApi();
  vi.restoreAllMocks();
});
afterAll(() => server.close());
