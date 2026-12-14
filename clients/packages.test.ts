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

// From the bottom up: a package uses only those below it, and knows nothing of those above.
const layers = ["secrets-client", "token-grant-receiver", "token-grant-mcp"];
// Only token-grant-mcp brings in the MCP SDK, so that the others are used without it.
const mcpSDK = "@modelcontextprotocol/sdk";
const mcpPackage = "token-grant-mcp";

describe.each(root.workspaces)("%s", (workspace) => {
  const pkg = read(`./${workspace}/package.json`);
  const used = { ...pkg.dependencies, ...pkg.peerDependencies, ...pkg.devDependencies };

  it("is one of the libraries of ADR-017 §5", () => {
    expect(layers).toContain(workspace);
    expect(pkg.name).toBe(`@teppen/${workspace}`);
  });

  it("uses only the libraries below it", () => {
    const below = layers.slice(0, layers.indexOf(workspace)).map((l) => `@teppen/${l}`);
    const teppen = Object.keys(used).filter((d) => d.startsWith("@teppen/"));
    expect(teppen.filter((d) => !below.includes(d))).toEqual([]);
  });

  it("brings in the MCP SDK only if it is the MCP package", () => {
    if (workspace !== mcpPackage) {
      expect(Object.keys(used)).not.toContain(mcpSDK);
    }
  });

  it("is an ES module for the same Node as the others, published in public", () => {
    expect(pkg.type).toBe("module");
    expect(pkg.engines?.node).toBe(root.engines?.node);
    expect(pkg.publishConfig?.access).toBe("public");
  });
});
