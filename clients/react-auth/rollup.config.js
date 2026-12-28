import commonjs from "@rollup/plugin-commonjs";
import nodeResolve from "@rollup/plugin-node-resolve";
import babel from "@rollup/plugin-babel";
import del from "rollup-plugin-delete";
import typescript from "@rollup/plugin-typescript";
import json from "@rollup/plugin-json";
import preserveDirectives from "rollup-plugin-preserve-directives";

const conf = {
  input: ["src/index.ts", "src/sso/index.ts"],
  output: {
    dir: "dist",
    format: "cjs",
    exports: "named",
    preserveModules: true,
    // handle default imports of external CommonJS packages (e.g. swr)
    interop: "auto",
  },
  // react / react-dom (including subpaths such as react/jsx-runtime) must not be
  // bundled so the consumer's React version (18 or 19) is used.
  // axios and swr are also kept external: the app gets their security
  // updates without a republish, and swr shares one cache with the app.
  external: [
    /^react($|\/)/,
    /^react-dom($|\/)/,
    /^axios($|\/)/,
    /^swr($|\/)/,
    /@babel\/runtime/,
    "fs",
  ],
  plugins: [
    preserveDirectives.default(),
    typescript({
      declaration: true,
      declarationDir: "dist",
      rootDir: "src",
    }),
    json(),
    // these are babel comfigurations
    babel({
      exclude: "node_modules/**",
      plugins: ["@babel/transform-runtime"],
      babelHelpers: "runtime",
    }),
    nodeResolve({ preferBuiltins: false, browser: true }),
    commonjs(),
    del({ targets: "dist/*" }),
  ],
};

export default conf;
