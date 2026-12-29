import type { ServerResponse } from "node:http";
import { setHeaders } from "@teppen/auth-core";
import { HttpException } from "@nestjs/common";

/** For the exception filters of the app, which write the body; the headers are set here. */
export function refusal(message: string, response: Response, res: ServerResponse): HttpException {
  const headers = new Headers(response.headers);
  headers.delete("Content-Type");
  setHeaders(res, headers);
  return new HttpException(message, response.status);
}
