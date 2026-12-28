// An app that uses the library: does what its argument says and prints the answer as JSON.
import { readFileSync } from "node:fs";
import { SecretsClient } from "@teppen/secrets-client";

const { address, issuerUrl, appId, systemUserId, keyFile, item } = JSON.parse(process.argv[2]);

const client = new SecretsClient({
  issuerUrl,
  appId,
  systemUserId,
  privateKey: readFileSync(keyFile, "utf8"),
  // The auth app of the test is not reached at its public URL.
  fetch: (url, init) => fetch(String(url).replace(issuerUrl, address), init),
});

try {
  const { id, version, kind, attributes, expiresAt, secrets } = await client.takeOut(item);
  console.log(JSON.stringify({ id, version, kind, attributes, expiresAt, secrets }));
} catch (e) {
  console.log(JSON.stringify({ name: e.name, status: e.status, code: e.code, error: e.error, requestId: e.requestId }));
}
