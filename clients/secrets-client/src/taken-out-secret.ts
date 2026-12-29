import { type Answer, isFields } from "./auth-app.js";
import { AuthAppUnavailableError } from "./errors.js";

/** An item's secret as it was taken out. Printing it or turning it into JSON leaves the secret out. */
export class TakenOutSecret {
  readonly id: string;
  /** Goes up when the secret is replaced. */
  readonly version: number;
  readonly kind: string;
  /** What is not secret, such as host or username. */
  readonly attributes: Readonly<Record<string, string>>;
  readonly expiresAt: Date | null;
  readonly #secrets: Readonly<Record<string, string>>;

  constructor(from: {
    id: string;
    version: number;
    kind: string;
    attributes: Record<string, string>;
    secrets: Record<string, string>;
    expiresAt: Date | null;
  }) {
    this.id = from.id;
    this.version = from.version;
    this.kind = from.kind;
    this.attributes = Object.freeze({ ...from.attributes });
    this.expiresAt = from.expiresAt;
    this.#secrets = Object.freeze({ ...from.secrets });
  }

  /** The secret fields, such as password or token. */
  get secrets(): Readonly<Record<string, string>> {
    return this.#secrets;
  }
}

const isStrings = (value: unknown): value is Record<string, string> =>
  isFields(value) && Object.values(value).every((v) => typeof v === "string");

export function readTakenOut({ body }: Answer): { secret: TakenOutSecret; maxAgeMs: number } {
  const { id, version, kind, attributes, secrets, expires_at: expiresAt, max_age: maxAge } = body;
  if (
    typeof id !== "string" ||
    typeof version !== "number" ||
    typeof kind !== "string" ||
    typeof maxAge !== "number" ||
    !isStrings(attributes) ||
    !isStrings(secrets) ||
    !(expiresAt === null || typeof expiresAt === "string")
  ) {
    throw new AuthAppUnavailableError("認証アプリの答えが秘密ではありません。");
  }
  return {
    secret: new TakenOutSecret({
      id,
      version,
      kind,
      attributes,
      secrets,
      expiresAt: expiresAt === null ? null : new Date(expiresAt),
    }),
    maxAgeMs: maxAge * 1000,
  };
}
