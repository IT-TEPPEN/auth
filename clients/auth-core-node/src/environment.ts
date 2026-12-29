/** Throws unless all of the names are set: an app with a part of the settings does not start. */
export function readEnvironment<Name extends string>(what: string, names: readonly Name[]): Record<Name, string> {
  const missing = names.filter((name) => !process.env[name]);
  if (missing.length > 0) throw new Error(`${what}には、環境変数 ${missing.join("・")} が必要です。`);
  return Object.fromEntries(names.map((name) => [name, process.env[name]])) as Record<Name, string>;
}
