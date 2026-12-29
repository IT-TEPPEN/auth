import { AppKey } from "./app-key.js";
import { logError } from "./auth-app-error.js";
import type { KeyStore } from "./key-store.js";

export type AppKeys = Readonly<{
  approved: AppKey | null;
  /** The key to be approved next; the approved one stays in use until then. */
  next: AppKey | null;
}>;

const NONE: AppKeys = { approved: null, next: null };

/** The app's keys in the key store, from which every process of the app goes on. */
export class AppKeyRepository {
  readonly #appId: string;
  readonly #store: KeyStore;
  /** The last change under way: one waits for the other. */
  #changing: Promise<void> = Promise.resolve();

  constructor(appId: string, store: KeyStore) {
    this.#appId = appId;
    this.#store = store;
  }

  /** Keys that cannot be read are no keys: the app goes on by having a new one approved. */
  async find(): Promise<AppKeys> {
    const text = await this.#store.read();
    if (!text) return NONE;
    let appId: unknown;
    let keys: AppKeys;
    try {
      const stored = JSON.parse(text) as Record<"app_id" | "approved_key" | "next_key", string | null>;
      appId = stored.app_id;
      keys = { approved: keyOf(stored.approved_key), next: keyOf(stored.next_key) };
    } catch {
      // Without the error: it could quote the secret.
      logError("the app's keys in the key store cannot be read", new Error("not the keys of an app"));
      return NONE;
    }
    if (appId !== this.#appId) {
      logError("the key store holds the keys of another app", new Error(String(appId)));
      return NONE;
    }
    return keys;
  }

  /** The next key as stored, whichever process made it: another would be approved in vain. */
  async next(): Promise<AppKey> {
    const { next } = await this.find();
    if (next === null) {
      throw new Error("アプリの鍵を保存できません。KeyStore の write で書いたものを、read で読めるか確かめてください。");
    }
    return next;
  }

  /** Makes the next key unless there is one: a key an owner requested the approval of must stay. */
  makeNext(): Promise<void> {
    return this.#change(async (keys) => (keys.next === null ? { ...keys, next: AppKey.generate() } : null));
  }

  /** Does nothing unless key is still the next one. */
  approveNext(key: AppKey): Promise<void> {
    return this.#change(async ({ next }) =>
      next !== null && (await next.thumbprint()) === (await key.thumbprint()) ? { approved: next, next: null } : null,
    );
  }

  /** change returns the keys to store, or null to leave them. */
  #change(change: (keys: AppKeys) => Promise<AppKeys | null>): Promise<void> {
    const changed = this.#changing.then(async () => {
      const keys = await change(await this.find());
      if (keys !== null) await this.#save(keys);
    });
    this.#changing = changed.catch(() => {}); // told to who asked for it
    return changed;
  }

  #save({ approved, next }: AppKeys): Promise<void> {
    return this.#store.write(
      JSON.stringify({
        app_id: this.#appId,
        approved_key: approved?.toPem() ?? null,
        next_key: next?.toPem() ?? null,
      }),
    );
  }
}

function keyOf(pem: string | null): AppKey | null {
  return pem === null ? null : AppKey.fromPem(pem);
}
