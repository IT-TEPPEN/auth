import { Person, SystemUser } from "./identities.js";

/** What the token of another app needs. Without scopes, no other app gets in. */
export type Needs = Readonly<{ scopes: readonly [string, ...string[]] }>;

/** What authorize takes: whom an API lets in, and nobody else. */
export type Allowed =
  | readonly [typeof Person]
  | readonly [typeof Person, Needs]
  | readonly [typeof SystemUser, Needs]
  | readonly [typeof Person, typeof SystemUser, Needs];

type Identity = typeof Person | typeof SystemUser;

/** Who gets in to an API that allows A. */
export type Who<A extends Allowed> = Extract<A[number], Identity>["prototype"];

export class Admission {
  readonly #kinds: ReadonlySet<unknown>;
  readonly scopes: Needs["scopes"] | null;

  /** allowed is checked here too: not every app is written in TypeScript. */
  constructor(allowed: Allowed) {
    const values: readonly unknown[] = allowed;
    const kinds = values.filter((value) => typeof value === "function");
    const [needs, ...rest] = values.filter((value) => typeof value !== "function");
    if (kinds.length === 0 || !kinds.every((kind) => kind === Person || kind === SystemUser) || rest.length > 0) {
      throw new TypeError(
        "authorize には、通す相手を書いてください。人なら Person、システムユーザーなら SystemUser です。",
      );
    }
    if (needs !== undefined && !areNeeds(needs)) {
      throw new TypeError('スコープは一覧で書いてください。例：{ scopes: ["orders:read"] }');
    }
    if (kinds.includes(SystemUser) && needs === undefined) {
      throw new TypeError('SystemUser を通すには、必要なスコープも書いてください。例：{ scopes: ["orders:read"] }');
    }
    this.#kinds = new Set(kinds);
    this.scopes = needs?.scopes ?? null;
  }

  allows(kind: Identity): boolean {
    return this.#kinds.has(kind);
  }
}

function areNeeds(value: unknown): value is Needs {
  const scopes = (value as Needs | null)?.scopes as unknown;
  return Array.isArray(scopes) && scopes.length > 0 && scopes.every((scope) => typeof scope === "string" && scope);
}
