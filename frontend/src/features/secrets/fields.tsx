import { useState } from "react";
import { field, TFieldRow } from "./form-values";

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

export function F_Secrets_ExpiresAt(props: { value: string; onChange: (value: string) => void; error?: string }) {
  return (
    <label className="text-sm">
      <span className="mb-1 block font-medium">期限（任意）</span>
      <span className="mb-1 block text-xs text-slate-500">秘密が使えなくなる日時です（トークンの有効期限など）。空のままなら期限なしです。</span>
      <input className={`${field} block`} type="datetime-local" value={props.value} onChange={(e) => props.onChange(e.target.value)} />
      {props.error && <span className="block text-xs text-red-600">{props.error}</span>}
    </label>
  );
}
