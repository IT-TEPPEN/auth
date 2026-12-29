import { mkdtemp, readdir, readFile, rm, stat } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { AppKeyRepository } from "./app-keys.js";
import { fileKeyStore } from "./key-store.js";

// How the auth app approves a key is tested through the frameworks in clients/contract.
let directory: string;
let path: string;

beforeEach(async () => {
  directory = await mkdtemp(join(tmpdir(), "auth-core-"));
  path = join(directory, "secret", "app-key.json");
});
afterEach(async () => {
  vi.restoreAllMocks();
  await rm(directory, { recursive: true });
});

const repository = (appId = "app-3Fq9LmT2") => new AppKeyRepository(appId, fileKeyStore(path));

it("goes on with the same key after a restart", async () => {
  await Promise.all([1, 2, 3].map(() => repository().makeNext()));
  const next = await repository().next();
  await repository().makeNext();
  expect(await (await repository().next()).thumbprint()).toBe(await next.thumbprint());

  await repository().approveNext(next);
  const keys = await repository().find();

  expect(await keys.approved?.thumbprint()).toBe(await next.thumbprint());
  expect(keys.next).toBeNull();
});

it("approves no other key than the next one", async () => {
  const keys = repository();
  await keys.makeNext();
  const first = await keys.next();
  await keys.approveNext(first);
  await keys.makeNext();

  await keys.approveNext(first);

  expect((await keys.find()).next).not.toBeNull();
});

it("keeps the key to the owner of the file, and out of the repository", async () => {
  await repository().makeNext();

  expect((await stat(path)).mode & 0o777).toBe(0o600);
  expect((await readdir(join(directory, "secret"))).sort()).toEqual([".gitignore", "app-key.json"]);
  expect(await readFile(join(directory, "secret", ".gitignore"), "utf8")).toBe("*\n");
});

it("has no key where it cannot be read, and does not log it", async () => {
  const log = vi.spyOn(console, "error").mockImplementation(() => {});
  await fileKeyStore(path).write('{"app_id": "app-3Fq9LmT2", "approved_key": "a secret", "next_key": null}');

  expect((await repository().find()).approved).toBeNull();
  expect(log.mock.calls.join()).not.toContain("a secret");

  await fileKeyStore(path).write("");
  await repository("app-other000").makeNext();
  expect((await repository().find()).next).toBeNull();
});
