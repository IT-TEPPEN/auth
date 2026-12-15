import js from "@eslint/js";
import { defineConfig } from "eslint/config";
import tseslint from "typescript-eslint";

export default defineConfig(
  // react-auth and fastauth are not workspaces: they keep their own checks.
  { ignores: ["react-auth", "fastauth", "**/dist"] },
  {
    files: ["**/*.{ts,js}"],
    extends: [js.configs.recommended, tseslint.configs.recommended],
  },
);
