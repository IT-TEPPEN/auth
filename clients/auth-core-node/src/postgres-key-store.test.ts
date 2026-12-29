import { createServer, type Server } from "node:http";
import type { AddressInfo } from "node:net";
import { json } from "node:stream/consumers";
import { KMS } from "@aws-sdk/client-kms";
import { Pool } from "pg";
import { afterAll, beforeAll, beforeEach, describe, expect, it } from "vitest";
import { postgresKeyStore } from "./postgres-key-store.js";

const url = process.env["TEST_POSTGRES_URL"];

type Input = { KeyId: string; EncryptionContext: object; Plaintext: string; CiphertextBlob: string };

/** The API of KMS: decrypts only with the key and the context by which it encrypted. */
function answer(operation: string, input: Input): [status: number, body: object] {
  const key = JSON.stringify([input.KeyId, input.EncryptionContext]);
  if (operation === "TrentService.Encrypt") {
    if (input.KeyId === "alias/refused") return [400, { __type: "AccessDeniedException" }];
    return [200, { CiphertextBlob: Buffer.from(JSON.stringify([key, input.Plaintext])).toString("base64") }];
  }
  const [sealedBy, plaintext] = JSON.parse(Buffer.from(input.CiphertextBlob, "base64").toString()) as [string, string];
  return sealedBy === key ? [200, { Plaintext: plaintext }] : [400, { __type: "InvalidCiphertextException" }];
}

describe.skipIf(url === undefined)("postgresKeyStore", () => {
  const pool = new Pool({ connectionString: url });
  let server: Server;
  let kms: KMS;

  beforeAll(async () => {
    server = createServer(async (req, res) => {
      const [status, body] = answer(String(req.headers["x-amz-target"]), (await json(req)) as Input);
      res.writeHead(status, { "Content-Type": "application/x-amz-json-1.1" }).end(JSON.stringify(body));
    });
    await new Promise<void>((resolve) => server.listen(0, "127.0.0.1", resolve));
    kms = new KMS({
      endpoint: `http://127.0.0.1:${(server.address() as AddressInfo).port}`,
      region: "ap-northeast-1",
      credentials: { accessKeyId: "test", secretAccessKey: "test" },
    });
  });
  beforeEach(async () => {
    await pool.query("DROP TABLE IF EXISTS app_keys");
    await pool.query("CREATE TABLE app_keys (app_id text PRIMARY KEY, ciphertext bytea NOT NULL)");
  });
  afterAll(async () => {
    server.closeAllConnections();
    server.close();
    await pool.end();
  });

  const storeOf = (appId: string, keyId = "alias/myapp") => postgresKeyStore(pool, appId, kms, keyId);

  it("reads nothing before the first write, and then the last text", async () => {
    const store = storeOf("app-3Fq9LmT2");

    expect(await store.read()).toBeNull();
    await store.write("一");
    await store.write("二");
    expect(await store.read()).toBe("二");
  });

  it("does not read the key of another app, even copied to its row", async () => {
    await storeOf("app-other000").write("one");
    expect(await storeOf("app-3Fq9LmT2").read()).toBeNull();

    await pool.query("UPDATE app_keys SET app_id = 'app-3Fq9LmT2'");

    await expect(storeOf("app-3Fq9LmT2").read()).rejects.toThrow();
  });

  it("stores nothing that is not encrypted", async () => {
    await expect(storeOf("app-3Fq9LmT2", "alias/refused").write("one")).rejects.toThrow();

    expect((await pool.query("SELECT * FROM app_keys")).rows).toEqual([]);
  });
});
