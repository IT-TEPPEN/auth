import { render } from "@testing-library/react";
import { RouterProvider, createMemoryRouter } from "react-router";
import { SWRConfig } from "swr";
import { resetMockApi } from "@/mocks/node";
import type { MockRole, MockSwitches } from "@/mocks/api";
import { routes } from "@/router";

// Renders the app at path, signed in as role, against the fake /api.
// Each render has its own SWR cache, so that tests do not see each other's data.
export function renderApp(path: string, role: MockRole = "admin", switches?: MockSwitches) {
  const api = resetMockApi(role, switches);
  const router = createMemoryRouter(routes, { initialEntries: [path] });
  const view = render(
    <SWRConfig value={{ provider: () => new Map(), dedupingInterval: 0 }}>
      <RouterProvider router={router} />
    </SWRConfig>
  );
  return { ...view, router, api };
}
