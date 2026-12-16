import { setupServer } from "msw/node";
import { MockApi, type MockRole, type MockSwitches } from "./api";
import { handlersFor } from "./handlers";

let api = new MockApi();
export const server = setupServer(...handlersFor(() => api));

// Starts from the fixtures again, signed in as role.
export function resetMockApi(role: MockRole = "admin", switches?: MockSwitches) {
  api = new MockApi(role, switches);
  return api;
}
