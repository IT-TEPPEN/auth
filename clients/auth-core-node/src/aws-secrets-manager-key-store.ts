import { setTimeout as sleep } from "node:timers/promises";
import type { KeyStore } from "./key-store.js";

const VISIBLE_WITHIN_MS = 5_000;
const LOOK_AGAIN_AFTER_MS = 200;

/** What the key store uses of SecretsManager of @aws-sdk/client-secrets-manager. */
export interface AwsSecretsManager {
  getSecretValue(input: { SecretId: string }): Promise<{ SecretString?: string | undefined }>;
  putSecretValue(input: { SecretId: string; SecretString: string }): Promise<unknown>;
}

/** A secret of AWS Secrets Manager that exists already, with or without a value. */
export function awsSecretsManagerKeyStore(client: AwsSecretsManager, secretId: string): KeyStore {
  async function read(): Promise<string | undefined> {
    try {
      return (await client.getSecretValue({ SecretId: secretId })).SecretString;
    } catch (e) {
      // Also a secret without a value
      if (e instanceof Error && e.name === "ResourceNotFoundException") return undefined;
      throw e;
    }
  }
  return {
    read,
    async write(text) {
      const before = await read();
      await client.putSecretValue({ SecretId: secretId, SecretString: text });
      // Secrets Manager is eventually consistent: a new key read as missing would be made again.
      const deadline = performance.now() + VISIBLE_WITHIN_MS;
      while ((await read()) === before && performance.now() < deadline) await sleep(LOOK_AGAIN_AFTER_MS);
    },
  };
}
