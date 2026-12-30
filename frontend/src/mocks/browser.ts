import { setupWorker } from "msw/browser";
import { MockApi, mockRoles, type MockRole } from "./api";
import { handlersFor } from "./handlers";

const roleKey = "mock-role";

// The role is chosen with ?mock-role=admin|user|anonymous|unverified|uninitialized and kept until changed.
function initialRole(): MockRole {
  const fromQuery = new URLSearchParams(window.location.search).get(roleKey);
  if (fromQuery && mockRoles.includes(fromQuery as MockRole)) {
    localStorage.setItem(roleKey, fromQuery);
    return fromQuery as MockRole;
  }
  const saved = localStorage.getItem(roleKey);
  return saved && mockRoles.includes(saved as MockRole) ? (saved as MockRole) : "admin";
}

export async function startMockWorker() {
  const api = new MockApi(initialRole(), { secretsEnabled: true, tokenGrantsEnabled: true });
  await setupWorker(...handlersFor(() => api)).start({ onUnhandledRequest: "bypass", quiet: true });
  console.info(`[mock] /api is answered by src/mocks (role: ${api.role}). Change it with ?mock-role=...`);
}
