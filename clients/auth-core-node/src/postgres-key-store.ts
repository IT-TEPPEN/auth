import type { KeyStore } from "./key-store.js";

/** What the key store uses of a Pool of pg. */
export interface PostgresPool {
  query(text: string, values: string[]): Promise<{ rows: { value?: string }[] }>;
}

/** The row of appId in the table app_keys (app_id text PRIMARY KEY, value text NOT NULL). */
export function postgresKeyStore(pool: PostgresPool, appId: string): KeyStore {
  return {
    async read() {
      const { rows } = await pool.query("SELECT value FROM app_keys WHERE app_id = $1", [appId]);
      return rows[0]?.value;
    },
    async write(text) {
      await pool.query(
        `INSERT INTO app_keys (app_id, value) VALUES ($1, $2)
         ON CONFLICT (app_id) DO UPDATE SET value = EXCLUDED.value`,
        [appId, text],
      );
    },
  };
}
