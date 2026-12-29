import { send, webRequest } from "@teppen/auth-core";
import type { Request as ExpressRequest, RequestHandler } from "express";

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
