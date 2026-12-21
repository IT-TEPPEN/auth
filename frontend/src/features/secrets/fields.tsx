import { useState } from "react";
import { field, kindValues, TFieldRow } from "./form-values";
import { TSecretKindField } from "./types";

// The API names an error of a field after its name (secrets.token), and of the whole by the list's
// name (secrets).
export function F_Secrets_FieldRows(props: {
  list: "attributes" | "secrets";
  legend: string;
  note: string;
  rows: TFieldRow[];
  onChange: (rows: TFieldRow[]) => void;
  errors: Record<string, string>;
}) {
  const { list, rows, errors } = props;
  const secret = list === "secrets";
  // A secret is typed hidden; a multi-line one (a private key) is pasted into a text area.
  const [multiline, setMultiline] = useState<boolean[]>([]);
  const set = (i: number, row: Partial<TFieldRow>) => props.onChange(rows.map((r, j) => (j === i ? { ...r, ...row } : r)));
  const remove = (i: number) => {
    props.onChange(rows.filter((_, j) => j !== i));
    setMultiline(multiline.filter((_, j) => j !== i));
  };
  const what = secret ? "秘密の欄" : "属性";

  return (
    <fieldset className="flex flex-col gap-2 text-sm">
      <legend className="mb-1 font-medium">{props.legend}</legend>
      <p className="text-xs text-slate-500">{props.note}</p>
      {rows.map((row, i) => (
        <div key={i} className="flex flex-col gap-1">
          <div className="flex items-start gap-2">
            <input
              aria-label={`${what} ${i + 1} の名前`}
              className={`${field} w-2/5 min-w-0 font-mono`}
              type="text"
              placeholder={secret ? "名前（例：token）" : "名前（例：host）"}
              value={row.name}
              onChange={(e) => set(i, { name: e.target.value })}
            />
            {secret && multiline[i] ? (
              <textarea
                aria-label={`${what} ${i + 1} の値`}
                className={`${field} min-w-0 flex-1 font-mono`}
                rows={4}
                autoComplete="off"
                spellCheck={false}
                value={row.value}
                onChange={(e) => set(i, { value: e.target.value })}
              />
            ) : (
              <input
                aria-label={`${what} ${i + 1} の値`}
                className={`${field} min-w-0 flex-1`}
                type={secret ? "password" : "text"}
                autoComplete={secret ? "new-password" : "off"}
                value={row.value}
                onChange={(e) => set(i, { value: e.target.value })}
              />
            )}
            <button type="button" className="shrink-0 py-1.5 text-xs text-red-700 hover:underline" onClick={() => remove(i)}>
              {`${what} ${i + 1} を消す`}
            </button>
          </div>
          {secret && (
            <label className="flex items-center gap-1 text-xs text-slate-600">
              <input
                type="checkbox"
                checked={!!multiline[i]}
                onChange={(e) => setMultiline(rows.map((_, j) => (j === i ? e.target.checked : !!multiline[j])))}
              />
              複数行で入れる（秘密鍵など。入れている間は値が見えます）
            </label>
          )}
          {row.name && errors[`${list}.${row.name}`] && <span className="text-xs text-red-600">{errors[`${list}.${row.name}`]}</span>}
        </div>
      ))}
      {errors[list] && <span className="text-xs text-red-600">{errors[list]}</span>}
      <div>
        <button
          type="button"
          className="rounded-md border border-slate-300 bg-white px-3 py-1 text-xs hover:bg-slate-100"
          onClick={() => props.onChange([...rows, { name: "", value: "" }])}
        >
          {`${what}を足す`}
        </button>
      </div>
    </fieldset>
  );
}

export function F_Secrets_ExpiresAt(props: { note: string; value: string; onChange: (value: string) => void; error?: string }) {
  return (
    <label className="text-sm">
      <span className="mb-1 block font-medium">期限（任意）</span>
      <span className="mb-1 block text-xs text-slate-500">{props.note}空のままなら期限なしです。</span>
      <input className={`${field} block`} type="datetime-local" value={props.value} onChange={(e) => props.onChange(e.target.value)} />
      {props.error && <span className="block text-xs text-red-600">{props.error}</span>}
    </label>
  );
}

// The fixed fields of a kind, each with its label; the API names an error after the field (attributes.port).
export function F_Secrets_KindFields(props: {
  list: "attributes" | "secrets";
  legend: string;
  note: string;
  fields: TSecretKindField[];
  // What was typed in; a field not typed in shows its initial value.
  typed: Record<string, string>;
  onChange: (typed: Record<string, string>) => void;
  errors: Record<string, string>;
}) {
  const { list, errors } = props;
  const secret = list === "secrets";
  const values = kindValues(props.fields, props.typed);
  const set = (name: string, value: string) => props.onChange({ ...props.typed, [name]: value });

  return (
    <fieldset className="flex flex-col gap-2 text-sm">
      <legend className="mb-1 font-medium">{props.legend}</legend>
      <p className="text-xs text-slate-500">{props.note}</p>
      {props.fields.map((f) => (
        <div key={f.name} className="flex flex-col gap-1">
          <div className={`flex gap-3 ${f.multiple ? "items-start" : "items-center"}`}>
            <span aria-hidden className="w-28 shrink-0">
              {f.label}
              {!f.required && <span className="text-xs text-slate-500">（任意）</span>}
            </span>
            {f.multiple && f.options ? (
              <F_Secrets_Choices label={f.label} options={f.options} value={values[f.name]} onChange={(value) => set(f.name, value)} />
            ) : f.options ? (
              <select aria-label={f.label} className={`${field} min-w-0 flex-1`} value={values[f.name]} onChange={(e) => set(f.name, e.target.value)}>
                {values[f.name] === "" && <option value="">選んでください</option>}
                {f.options.map((o) => (
                  <option key={o} value={o}>
                    {o}
                  </option>
                ))}
              </select>
            ) : f.format === "ssh_private_key" ? (
              <textarea
                aria-label={f.label}
                className={`${field} min-w-0 flex-1 font-mono`}
                rows={6}
                autoComplete="off"
                spellCheck={false}
                placeholder="-----BEGIN OPENSSH PRIVATE KEY-----"
                value={values[f.name]}
                onChange={(e) => set(f.name, e.target.value)}
              />
            ) : (
              <input
                aria-label={f.label}
                className={`${field} min-w-0 flex-1 ${f.format === "ssh_public_key" ? "font-mono" : ""}`}
                type={secret ? "password" : f.format === "url" ? "url" : "text"}
                placeholder={f.format === "ssh_public_key" ? "ssh-ed25519 AAAA…（ssh-keyscan の出力から、ホスト名を除いたもの）" : undefined}
                inputMode={f.format === "port" || f.format === "positive_integer" ? "numeric" : undefined}
                autoComplete={secret ? "new-password" : "off"}
                value={values[f.name]}
                onChange={(e) => set(f.name, e.target.value)}
              />
            )}
          </div>
          {f.format === "url" && values[f.name].startsWith("http://") && (
            <span className="text-xs text-amber-700">暗号化されない接続です。トークンが通り道で読まれるおそれがあります。</span>
          )}
          {errors[`${list}.${f.name}`] && <span className="text-xs text-red-600">{errors[`${list}.${f.name}`]}</span>}
        </div>
      ))}
      {errors[list] && <span className="text-xs text-red-600">{errors[list]}</span>}
    </fieldset>
  );
}

// Some of the options, kept as the API takes them: separated by commas, in the order of the options.
function F_Secrets_Choices(props: { label: string; options: string[]; value: string; onChange: (value: string) => void }) {
  const chosen = props.value.split(",").filter((o) => o !== "");
  const toggle = (option: string, on: boolean) => props.onChange(props.options.filter((o) => (o === option ? on : chosen.includes(o))).join(","));
  return (
    <div role="group" aria-label={props.label} className="flex min-w-0 flex-1 flex-wrap gap-x-4 gap-y-1">
      {props.options.map((o) => (
        <label key={o} className="flex items-center gap-1 font-mono text-xs">
          <input type="checkbox" checked={chosen.includes(o)} onChange={(e) => toggle(o, e.target.checked)} />
          {o}
        </label>
      ))}
    </div>
  );
}
