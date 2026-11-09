import { setupServer } from "msw/node";
import { MockApi, type MockRole } from "./api";
import { handlersFor } from "./handlers";

let api = new MockApi();
export const server = setupServer(...handlersFor(() => api));

// Starts from the fixtures again, signed in as role.
export function resetMockApi(role: MockRole = "admin") {
  api = new MockApi(role);
  return api;
}
