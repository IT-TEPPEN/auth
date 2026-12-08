import { http, HttpResponse } from "msw";
import type { MockApi } from "./api";

// Every /api request goes to the mock API (read through api() so that tests can start over).
export function handlersFor(api: () => MockApi) {
  return [
    http.all("*/api/*", async ({ request }) => {
      let body: unknown;
      const text = await request.text();
      if (text) {
        try {
          body = JSON.parse(text);
        } catch {
          body = text;
        }
      }
      const res = api().handle(request.method, request.url, body);
      if (res.text !== undefined) return new HttpResponse(res.text, { status: res.status, headers: res.headers });
      return res.body === undefined
        ? new HttpResponse(null, { status: res.status })
        : HttpResponse.json(res.body as Record<string, unknown>, { status: res.status });
    }),
  ];
}
