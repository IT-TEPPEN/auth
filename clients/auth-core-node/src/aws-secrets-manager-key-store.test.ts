import { createServer, type Server } from "node:http";
import type { AddressInfo } from "node:net";
import { json } from "node:stream/consumers";
import { SecretsManager } from "@aws-sdk/client-secrets-manager";
import { afterEach, beforeEach, expect, it } from "vitest";
import { awsSecretsManagerKeyStore } from "./aws-secrets-manager-key-store.js";
import type { KeyStore } from "./key-store.js";

type Answer = [status: number, body: object];
const has = (text: string): Answer => [200, { SecretString: text }];
const refused = (type: string): Answer => [400, { __type: type }];
const hasNoValue = refused("ResourceNotFoundException");

// The API of Secrets Manager: gives answers in turn, and keeps what it was asked.
let answers: Answer[];
let asked: [operation: string, input: unknown][];
let server: Server;
let store: KeyStore;

beforeEach(async () => {
  answers = [];
  asked = [];
  server = createServer(async (req, res) => {
    asked.push([String(req.headers["x-amz-target"]).replace("secretsmanager.", ""), await json(req)]);
    const [status, body] = answers.shift() ?? refused("UnexpectedRequest");
    res.writeHead(status, { "Content-Type": "application/x-amz-json-1.1" }).end(JSON.stringify(body));
  });
  await new Promise<void>((resolve) => server.listen(0, "127.0.0.1", resolve));
  const client = new SecretsManager({
    endpoint: `http://127.0.0.1:${(server.address() as AddressInfo).port}`,
    region: "ap-northeast-1",
    credentials: { accessKeyId: "test", secretAccessKey: "test" },
  });
  store = awsSecretsManagerKeyStore(client, "myapp/app-key");
});
afterEach(() => {
  server.closeAllConnections();
  server.close();
});

const get = ["GetSecretValue", { SecretId: "myapp/app-key" }];

it("reads nothing before the first write, and then the text", async () => {
  answers = [hasNoValue, has("one")];

  expect(await store.read()).toBeUndefined();
  expect(await store.read()).toBe("one");
});

it("ends a write when the text can be read", async () => {
  answers = [hasNoValue, [200, {}], hasNoValue, has("one")];

  await store.write("one");

  const [read, put, ...looked] = asked;
  expect([read, ...looked]).toEqual([get, get, get]);
  expect(put).toEqual(["PutSecretValue", expect.objectContaining({ SecretId: "myapp/app-key", SecretString: "one" })]);
});

it("does not take a refusal for a missing key", async () => {
  answers = [refused("AccessDeniedException")];

  await expect(store.read()).rejects.toThrow();
});

it("does not make the secret", async () => {
  answers = [hasNoValue, hasNoValue];

  await expect(store.write("one")).rejects.toThrow();
});
