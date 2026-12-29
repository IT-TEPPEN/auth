// The rules every TypeScript library follows (ADR-017 §5), checked on each package.json.
import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";

type PackageJSON = {
  name: string;
  type?: string;
  engines?: { node?: string };
  publishConfig?: { access?: string };
  dependencies?: Record<string, string>;
  peerDependencies?: Record<string, string>;
  devDependencies?: Record<string, string>;
};

const read = (path: string): PackageJSON => JSON.parse(readFileSync(new URL(path, import.meta.url), "utf8"));

const root = read("./package.json") as PackageJSON & { workspaces: string[] };

// The library of each directory, and the libraries it uses.
const libraries: Record<string, { name: string; uses: string[] }> = {
  "secrets-client": { name: "@teppen/secrets-client", uses: [] },
  "token-grant-receiver": { name: "@teppen/token-grant-receiver", uses: ["@teppen/secrets-client"] },
  "token-grant-mcp": {
    name: "@teppen/token-grant-mcp",
    uses: ["@teppen/secrets-client", "@teppen/token-grant-receiver"],
  },
  "auth-core-node": { name: "@teppen/auth-core", uses: [] },
  "hono-auth": { name: "@teppen/hono-auth", uses: ["@teppen/auth-core"] },
  "express-auth": { name: "@teppen/express-auth", uses: ["@teppen/auth-core"] },
  "nest-auth": { name: "@teppen/nest-auth", uses: ["@teppen/auth-core"] },
  "vue-auth": { name: "@teppen/vue-auth", uses: [] },
};
// Only token-grant-mcp brings in the MCP SDK, so that the others are used without it.
const mcpSDK = "@modelcontextprotocol/sdk";
const mcpPackage = "token-grant-mcp";
// They run in browsers, whatever Node builds the app.
const screens = ["vue-auth"];

describe.each(root.workspaces)("%s", (workspace) => {
  const pkg = read(`./${workspace}/package.json`);
  const used = { ...pkg.dependencies, ...pkg.peerDependencies, ...pkg.devDependencies };

  it("is one of the libraries of ADR-017 §5", () => {
    expect(pkg.name).toBe(libraries[workspace]?.name);
  });

  it("uses only the libraries it may", () => {
    const teppen = Object.keys(used).filter((d) => d.startsWith("@teppen/"));
    expect(teppen.filter((d) => !libraries[workspace]?.uses.includes(d))).toEqual([]);
  });

  it("shares no code with a framework if it is the core", () => {
    if (pkg.name === "@teppen/auth-core") {
      expect(Object.keys(used).sort()).toEqual(["jose", "openid-client"]);
    }
  });

  it("brings in the MCP SDK only if it is the MCP package", () => {
    if (workspace !== mcpPackage) {
      expect(Object.keys(used)).not.toContain(mcpSDK);
    }
  });

  it("is an ES module for the same Node as the others, published in public", () => {
    expect(pkg.type).toBe("module");
    expect(pkg.engines?.node).toBe(screens.includes(workspace) ? undefined : root.engines?.node);
    expect(pkg.publishConfig?.access).toBe("public");
  });
});
