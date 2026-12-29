import { createHash, randomBytes } from "node:crypto";
import { setTimeout as sleep } from "node:timers/promises";
import { AuthAppError, logError, SignInEnded } from "./auth-app-error.js";
import type { OidcClient, Tokens } from "./oidc-client.js";
import type { SessionStore } from "./session-store.js";

// As long as a sign-in of the auth app lasts at most (its ADR-027 §2).
export const SESSION_SECONDS = 30 * 24 * 3600;
const CHECK_AFTER_SECONDS = 300;
// Longer than the requests of one check may take.
const CLAIM_SECONDS = 25;
const WAIT_MILLISECONDS = 10_000;

export type UserOrganization = Readonly<{ id: number; name: string; full_name: string }>;

/**
 * Who is signed in, as the auth app said within the last minutes. Without a profile there, the names
 * and numbers are null; organizations is null if the app may not read them.
 */
export type SignedInUser = Readonly<{
  id: number;
  email: string | null;
  name: string | null;
  last_name: string | null;
  first_name: string | null;
  employee_num: string | null;
  phs_number: string | null;
  organizations: readonly UserOrganization[] | null;
}>;

// All times are of the clock, in seconds: every process of the app reads them.
export type Session = Readonly<{
  user: SignedInUser;
  access_token: string;
  refresh_token: string;
  id_token: string;
  checked_at: number;
  expires_at: number;
  // One request checks at a time: a refresh token used twice stops every sign-in of the person.
  claimed_until: number;
  /** What the sign-in asked for (OidcClient.asksFor). */
  asked_for: string;
}>;

/** Who is signed in to this app, by the session ID in the browser's cookie. */
export class AppSessions {
  readonly #store: SessionStore;
  readonly #client: OidcClient;

  constructor(store: SessionStore, client: OidcClient) {
    this.#store = store;
    this.#client = client;
  }

  /** Returns the ID of a new session. */
  async start(subject: string, tokens: Tokens, askedFor: string): Promise<string> {
    const user = await this.#readUser(subject, tokens.accessToken);
    const now = clock();
    const session: Session = {
      user,
      access_token: tokens.accessToken,
      refresh_token: tokens.refreshToken,
      id_token: tokens.idToken,
      checked_at: now,
      expires_at: now + SESSION_SECONDS,
      claimed_until: 0,
      asked_for: askedFor,
    };
    const id = randomBytes(32).toString("base64url");
    await this.#store.add(keyOf(id), JSON.stringify(session), new Date(session.expires_at * 1000));
    return id;
  }

  async findIdToken(id: string): Promise<string | null> {
    return parse(await this.#store.read(keyOf(id)))?.id_token ?? null;
  }

  async end(id: string): Promise<void> {
    await this.#store.delete(keyOf(id));
  }

  /**
   * null if nobody is signed in any more, or has yet to be asked for something the app now needs. The
   * access token is another one than refusedToken. Throws AuthAppError if the auth app cannot be asked
   * when it has to be.
   */
  async find(id: string, refusedToken?: string): Promise<Session | null> {
    const key = keyOf(id);
    const giveUpAt = performance.now() + WAIT_MILLISECONDS;
    for (;;) {
      const text = await this.#store.read(key);
      const session = parse(text);
      const now = clock();
      if (!text || session === null || now >= session.expires_at) return null;
      if (!includesAll(session.asked_for, this.#client.asksFor)) return null;
      if (now < session.checked_at + CHECK_AFTER_SECONDS && session.access_token !== refusedToken) return session;
      if (now >= session.claimed_until) {
        const claimed = JSON.stringify(claim(session));
        if (await this.#store.replace(key, text, claimed)) return this.#check(key, claimed, session);
      } else if (performance.now() >= giveUpAt) {
        throw new AuthAppError("another request is still asking the auth app");
      } else {
        await sleep(100);
      }
    }
  }

  /**
   * Asks the auth app whether the person is still signed in, and who they are now. stored is the
   * claimed text; session is what it holds without the claim.
   */
  async #check(key: string, stored: string, session: Session): Promise<Session | null> {
    try {
      const tokens = await this.#client.refresh(session.refresh_token);
      // Kept before anything else can fail: the one before may not be used again.
      session = {
        ...session,
        access_token: tokens.accessToken,
        refresh_token: tokens.refreshToken,
        id_token: tokens.idToken,
      };
      const kept = JSON.stringify(claim(session));
      if (!(await this.#store.replace(key, stored, kept))) return null; // signed out meanwhile
      stored = kept;
      const user = await this.#readUser(String(session.user.id), tokens.accessToken);
      const checked = { ...session, user, checked_at: clock() };
      return (await this.#store.replace(key, stored, JSON.stringify(checked))) ? checked : null;
    } catch (e) {
      if (e instanceof SignInEnded) {
        await this.#store.delete(key);
        return null;
      }
      await this.#store.replace(key, stored, JSON.stringify(session));
      throw e;
    }
  }

  async #readUser(subject: string, accessToken: string): Promise<SignedInUser> {
    const claims = await this.#client.userInfo(accessToken, subject);
    return {
      id: Number(subject),
      email: claims.email ?? null,
      name: claims.name ?? null,
      last_name: claims.family_name ?? null,
      first_name: claims.given_name ?? null,
      employee_num: (claims["employee_num"] as string | undefined) ?? null,
      phs_number: (claims["phs_number"] as string | undefined) ?? null,
      organizations:
        (claims["organizations"] as UserOrganization[] | undefined)?.map(({ id, name, full_name }) => ({
          id,
          name,
          full_name,
        })) ?? null,
    };
  }
}

/** Lists separated by spaces. A session of an older version of this library has none. */
function includesAll(asked: string | undefined, needed: string): boolean {
  const had = new Set(asked?.split(" "));
  return needed.split(" ").every((one) => had.has(one));
}

function clock(): number {
  return Date.now() / 1000;
}

function claim(session: Session): Session {
  return { ...session, claimed_until: clock() + CLAIM_SECONDS };
}

/** The store holds only the hash: who reads it cannot take over a session. */
function keyOf(id: string): string {
  return createHash("sha256").update(id).digest("hex");
}

function parse(text: string | null | undefined): Session | null {
  if (!text) return null;
  try {
    const session = JSON.parse(text) as Session;
    if (typeof session.user.id === "number" && typeof session.refresh_token === "string") return session;
  } catch {
    // Told below, without the text: it is a secret.
  }
  logError("a session in the session store cannot be read", new Error("not a session"));
  return null;
}
