import type { KeyStore } from "./key-store.js";

/** What the key store uses of a Pool of pg. */
export interface PostgresPool {
  query(text: string, values: (string | Uint8Array)[]): Promise<{ rows: { ciphertext?: Uint8Array }[] }>;
}

type KmsKey = { KeyId: string; EncryptionContext: Record<string, string> };

/** What the key store uses of KMS of @aws-sdk/client-kms. */
export interface AwsKms {
  encrypt(input: KmsKey & { Plaintext: Uint8Array }): Promise<{ CiphertextBlob?: Uint8Array | undefined }>;
  decrypt(input: KmsKey & { CiphertextBlob: Uint8Array }): Promise<{ Plaintext?: Uint8Array | undefined }>;
}

/**
 * The row of appId in the table app_keys (app_id text PRIMARY KEY, ciphertext bytea NOT NULL).
 *
 * @param kmsKeyId a symmetric key of the app's own
 */
export function postgresKeyStore(pool: PostgresPool, appId: string, kms: AwsKms, kmsKeyId: string): KeyStore {
  // A row copied to another app_id cannot be decrypted.
  const key: KmsKey = { KeyId: kmsKeyId, EncryptionContext: { app_id: appId } };
  return {
    async read() {
      const { rows } = await pool.query("SELECT ciphertext FROM app_keys WHERE app_id = $1", [appId]);
      const ciphertext = rows[0]?.ciphertext;
      if (ciphertext === undefined) return null;
      const { Plaintext } = await kms.decrypt({ ...key, CiphertextBlob: ciphertext });
      return new TextDecoder().decode(Plaintext);
    },
    async write(text) {
      const { CiphertextBlob } = await kms.encrypt({ ...key, Plaintext: new TextEncoder().encode(text) });
      if (CiphertextBlob === undefined) throw new Error("KMS が暗号文を返しませんでした。");
      await pool.query(
        `INSERT INTO app_keys (app_id, ciphertext) VALUES ($1, $2)
         ON CONFLICT (app_id) DO UPDATE SET ciphertext = EXCLUDED.ciphertext`,
        [appId, CiphertextBlob],
      );
    },
  };
}
