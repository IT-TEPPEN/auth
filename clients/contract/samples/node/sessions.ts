import { DatabaseSync } from "node:sqlite";
import type { SessionStore } from "@teppen/auth-core";

const db = new DatabaseSync(process.env["SESSION_DB"]!, { timeout: 10_000 });

export const sessionStore: SessionStore = {
  async read(key) {
    const row = db.prepare("SELECT value FROM app_sessions WHERE key = ?").get(key);
    return row?.["value"] as string | undefined;
  },
  async add(key, value, expiresAt) {
    const row = [key, value, expiresAt.getTime() / 1000];
    db.prepare("INSERT INTO app_sessions (key, value, expires_at) VALUES (?, ?, ?)").run(...row);
  },
  async replace(key, oldValue, newValue) {
    const update = db.prepare("UPDATE app_sessions SET value = ? WHERE key = ? AND value = ?");
    return update.run(newValue, key, oldValue).changes === 1;
  },
  async delete(key) {
    db.prepare("DELETE FROM app_sessions WHERE key = ?").run(key);
  },
};
