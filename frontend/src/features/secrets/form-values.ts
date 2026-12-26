import { TSecretKindField } from "./types";

export const field = "rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm";
export const input = `w-full ${field}`;

export type TFieldRow = { name: string; value: string };

// The rows as the API takes them; a row left empty is not sent.
export const toRecord = (rows: TFieldRow[]): Record<string, string> =>
  Object.fromEntries(rows.filter((r) => r.name !== "" || r.value !== "").map((r) => [r.name, r.value]));

// The values of a kind's fields as the form shows them: a field not typed in has its initial value.
export const kindValues = (fields: TSecretKindField[], typed: Record<string, string>): Record<string, string> =>
  Object.fromEntries(fields.map((f) => [f.name, typed[f.name] ?? f.initial ?? ""]));

// The values as the API takes them: an optional field left empty is not sent (a secret field cannot
// be empty).
export const kindValuesToSend = (fields: TSecretKindField[], typed: Record<string, string>): Record<string, string> =>
  Object.fromEntries(Object.entries(kindValues(fields, typed)).filter(([name, value]) => value !== "" || fields.some((f) => f.name === name && f.required)));

// datetime-local is in the browser's time; the API takes RFC 3339.
export const toExpiresAt = (local: string): string | null =>
  local === "" ? null : new Date(local).toISOString().replace(/\.\d+Z$/, "Z");

// The fields of an answer that the form shows under its inputs; the others go in the message.
export const shownUnderInputs = (fields: Record<string, string>, placed: (field: string) => boolean) =>
  Object.keys(fields).length > 0 && Object.keys(fields).every(placed);
