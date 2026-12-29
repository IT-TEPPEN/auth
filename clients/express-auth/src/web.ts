import type { Request as ExpressRequest, RequestHandler, Response as ExpressResponse } from "express";

/** answer returns the response, or null to go on to the next handler. */
export function handler(answer: (request: Request, req: ExpressRequest) => Promise<Response | null>): RequestHandler {
  return (req, res, next) => {
    // Express 4 does not wait for a promise: an error has to be given to next.
    (async () => {
      const response = await answer(webRequest(req), req);
      if (response === null) return false;
      await send(response, res);
      return true;
    })().then((answered) => {
      if (!answered) next();
    }, next);
  };
}

/** Without the body. The host is made up: the URL of the app is a setting, not what the request says. */
function webRequest(req: ExpressRequest): Request {
  const headers = new Headers();
  for (const [name, value] of Object.entries(req.headers)) {
    if (value !== undefined) headers.set(name, Array.isArray(value) ? value.join(", ") : value);
  }
  return new Request(`http://app.invalid${req.originalUrl}`, { method: req.method, headers });
}

async function send(response: Response, res: ExpressResponse): Promise<void> {
  const body = Buffer.from(await response.arrayBuffer());
  res.status(response.status);
  for (const [name, value] of response.headers) {
    if (name !== "set-cookie") res.setHeader(name, value);
  }
  // Beside the cookies the app has set already.
  for (const cookie of response.headers.getSetCookie()) res.append("Set-Cookie", cookie);
  res.end(body);
}
