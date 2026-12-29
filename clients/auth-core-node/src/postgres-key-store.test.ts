import { Pool } from "pg";
import { afterAll, beforeEach, describe, expect, it } from "vitest";
import { postgresKeyStore } from "./postgres-key-store.js";

const url = process.env["TEST_POSTGRES_URL"];

describe.skipIf(url === undefined)("postgresKeyStore", () => {
  const pool = new Pool({ connectionString: url });

  beforeEach(async () => {
    await pool.query("DROP TABLE IF EXISTS app_keys");
    await pool.query("CREATE TABLE app_keys (app_id text PRIMARY KEY, value text NOT NULL)");
  });
  afterAll(() => pool.end());

  it("reads nothing before the first write, and then the last text", async () => {
    const store = postgresKeyStore(pool, "app-3Fq9LmT2");

    expect(await store.read()).toBeUndefined();
    await store.write("one");
    await store.write("two");
    expect(await store.read()).toBe("two");
  });

  it("keeps the keys of each app apart", async () => {
    await postgresKeyStore(pool, "app-3Fq9LmT2").write("one");
    await postgresKeyStore(pool, "app-other000").write("two");

    expect(await postgresKeyStore(pool, "app-3Fq9LmT2").read()).toBe("one");
  });
});
