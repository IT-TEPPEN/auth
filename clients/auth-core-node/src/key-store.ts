import { randomUUID } from "node:crypto";
import { mkdir, readFile, rename, rm, writeFile } from "node:fs/promises";
import { dirname, join } from "node:path";

/**
 * Where the app keeps its private key: one text, a secret, that write replaces as a whole. read gives
 * null until the first write. Every process of the app uses the same place.
 */
export interface KeyStore {
  read(): Promise<string | null | undefined>;
  write(text: string): Promise<void>;
}

export function fileKeyStore(path: string): KeyStore {
  return {
    async read() {
      try {
        return await readFile(path, "utf8");
      } catch (e) {
        if ((e as NodeJS.ErrnoException).code === "ENOENT") return null;
        throw e;
      }
    },
    async write(text) {
      const directory = dirname(path);
      const made = await mkdir(directory, { recursive: true, mode: 0o700 });
      // A secret stays out of the repository.
      if (made !== undefined) await writeFile(join(directory, ".gitignore"), "*\n");
      // Renamed into place, so that a reader never sees half of it.
      const temporary = `${path}.${randomUUID()}`;
      try {
        await writeFile(temporary, text, { mode: 0o600, flag: "wx" });
        await rename(temporary, path);
      } catch (e) {
        await rm(temporary, { force: true });
        throw e;
      }
    },
  };
}
