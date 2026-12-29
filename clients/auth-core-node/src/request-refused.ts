/** The request may not go on; response() is the answer. */
export class RequestRefused extends Error {
  readonly status: number;
  readonly headers: Readonly<Record<string, string>>;

  constructor(status: number, message: string, headers: Readonly<Record<string, string>> = {}) {
    super(message);
    this.name = "RequestRefused";
    this.status = status;
    this.headers = headers;
  }

  response(): Response {
    return Response.json(
      { detail: this.message },
      { status: this.status, headers: { "Cache-Control": "no-store", ...this.headers } },
    );
  }
}

/** Signing in would let the person in. */
export class NotSignedIn extends RequestRefused {
  constructor() {
    super(401, "サインインしていません。");
  }
}
