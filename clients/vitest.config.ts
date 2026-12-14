import { readFileSync } from "node:fs";
import { defineConfig } from "vitest/config";

// The workspaces in package.json are the packages to test, so that a new package is not left out.
const workspaces: string[] = JSON.parse(readFileSync(new URL("./package.json", import.meta.url), "utf8")).workspaces;

export default defineConfig({
  test: {
    include: ["*.test.ts", ...workspaces.map((w) => `${w}/src/**/*.test.ts`)],
  },
});
