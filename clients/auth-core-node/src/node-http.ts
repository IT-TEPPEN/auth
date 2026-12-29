import type { IncomingMessage, ServerResponse } from "node:http";

/**
 * Without the body. The host is made up: the URL of the app is a setting, not what the request says.
 * Express keeps in originalUrl what its routers take out of url.
 */
export function webRequest(req: IncomingMessage & { originalUrl?: string }): Request {
  const headers = new Headers();
  for (const [name, value] of Object.entries(req.headers)) {
    if (value !== undefined) headers.set(name, Array.isArray(value) ? value.join(", ") : value);
  }
  return new Request(`http://app.invalid${req.originalUrl ?? req.url}`, { method: req.method ?? "GET", headers });
}

/** Beside the cookies the app has set already. */
export function setHeaders(res: ServerResponse, headers: Headers): void {
  for (const [name, value] of headers) {
    if (name === "set-cookie") res.appendHeader(name, value);
    else res.setHeader(name, value);
  }
}

export async function send(response: Response, res: ServerResponse): Promise<void> {
  const body = Buffer.from(await response.arrayBuffer());
  res.statusCode = response.status;
  setHeaders(res, response.headers);
  res.end(body);
}
