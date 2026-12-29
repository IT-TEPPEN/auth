import type { Profile } from "./app-sessions.js";
import type { OtherApi } from "./other-api.js";

/** Of the token another app came with: what it may do here, and its ID for the audit log. */
type FromApp<ClientId> = Readonly<{ clientId: ClientId; scopes: readonly string[]; jti: ClientId }>;

/** A person, whether they use this app themselves or another app calls it for them. */
export class Person implements FromApp<string | null> {
  readonly id: number;
  /** The app that calls for them; null if they use this app themselves. */
  readonly clientId: string | null;
  readonly scopes: readonly string[];
  readonly jti: string | null;
  /** Only of who uses this app themselves. */
  readonly profile: Profile | null;
  readonly #trade: (api: OtherApi) => Promise<string>;

  constructor(
    id: number,
    app: FromApp<string> | null,
    profile: Profile | null,
    trade: (api: OtherApi) => Promise<string>,
  ) {
    this.id = id;
    this.clientId = app?.clientId ?? null;
    this.scopes = app?.scopes ?? [];
    this.jti = app?.jti ?? null;
    this.profile = profile;
    this.#trade = trade;
  }

  /** The token to call api with as this person. Ends the request if there is none. */
  tokenFor(api: OtherApi): Promise<string> {
    return this.#trade(api);
  }
}

/** A system user of another app, which calls for nobody. */
export class SystemUser implements FromApp<string> {
  readonly id: string;
  readonly clientId: string;
  readonly scopes: readonly string[];
  readonly jti: string;

  constructor(id: string, app: FromApp<string>) {
    this.id = id;
    this.clientId = app.clientId;
    this.scopes = app.scopes;
    this.jti = app.jti;
  }
}
