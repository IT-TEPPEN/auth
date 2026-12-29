/**
 * Where the app keeps who is signed in: texts, which are secrets, by key. Every process of the app
 * uses the same place.
 */
export interface SessionStore {
  read(key: string): Promise<string | null | undefined>;
  /** After expiresAt the app may delete it. */
  add(key: string, value: string, expiresAt: Date): Promise<void>;
  /** Atomic: writes newValue only where the value is still oldValue, and tells whether it did. */
  replace(key: string, oldValue: string, newValue: string): Promise<boolean>;
  delete(key: string): Promise<void>;
}
