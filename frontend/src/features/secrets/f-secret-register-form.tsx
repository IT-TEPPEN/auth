import { useState } from "react";
import { describeApiError } from "@/features/common/api-error";
import { TGroup } from "@/features/groups/types";
import { usages } from "./usages";
import { F_Secrets_ExpiresAt, F_Secrets_FieldRows, F_Secrets_KindFields } from "./fields";
import { initialValues, kindOf, secretKinds, TSecretKind } from "./kinds";
import { input, shownUnderInputs, TFieldRow, toExpiresAt, toRecord } from "./form-values";
import { registerSecret } from "./requests";
import { TSecret, TSecretUsage } from "./types";

const splitTags = (s: string) =>
  s
    .split(/[,、]/)
    .map((t) => t.trim())
    .filter((t) => t !== "");

// The API checks the values; the form shows its answer under each input.
export default function F_Secrets_RegisterForm(props: { group: TGroup; onRegistered: (secret: TSecret) => void; onCancel: () => void }) {
  const [name, setName] = useState("");
  const [tags, setTags] = useState("");
  // ① is the default (ADR-016 §5): people need not touch the value.
  const [usage, setUsage] = useState<TSecretUsage>("mediated");
  const [kind, setKind] = useState<TSecretKind>("generic");
  const fixed = kindOf(kind)?.fields;
  const [attributes, setAttributes] = useState<TFieldRow[]>([]);
  const [secrets, setSecrets] = useState<TFieldRow[]>([{ name: "", value: "" }]);
  // The values of a kind's fixed fields; choosing a kind starts them anew.
  const [kindAttributes, setKindAttributes] = useState<Record<string, string>>({});
  const [kindSecrets, setKindSecrets] = useState<Record<string, string>>({});
  const chooseKind = (value: TSecretKind) => {
    const fields = kindOf(value)?.fields;
    setKind(value);
    setKindAttributes(fields ? initialValues(fields.attributes) : {});
    setKindSecrets(fields ? initialValues(fields.secrets) : {});
    setErrors({});
  };
  const sentAttributes = fixed ? kindAttributes : toRecord(attributes);
  const sentSecrets = fixed ? kindSecrets : toRecord(secrets);
  const [expiresAt, setExpiresAt] = useState("");
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [message, setMessage] = useState("");
  const [sending, setSending] = useState(false);

  const onSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setErrors({});
    setMessage("");
    setSending(true);
    try {
      const { data } = await registerSecret({
        group_id: props.group.id,
        kind,
        name,
        tags: splitTags(tags),
        usage,
        attributes: sentAttributes,
        secrets: sentSecrets,
        expires_at: toExpiresAt(expiresAt),
      });
      props.onRegistered(data);
    } catch (err) {
      const { fields } = describeApiError(err);
      setErrors(fields);
      const placed = (f: string) =>
        ["kind", "name", "tags", "usage", "attributes", "secrets"].includes(f) ||
        f.startsWith("tags.") ||
        [...Object.keys(sentAttributes).map((n) => `attributes.${n}`), ...Object.keys(sentSecrets).map((n) => `secrets.${n}`)].includes(f) ||
        [...(fixed?.attributes ?? []).map((k) => `attributes.${k.name}`), ...(fixed?.secrets ?? []).map((k) => `secrets.${k.name}`)].includes(f);
      if (!shownUnderInputs(fields, placed)) setMessage(describeApiError(err, { withFields: true }).message);
      setSending(false);
    }
  };
  const tagErrors = Object.entries(errors).filter(([f]) => f === "tags" || f.startsWith("tags."));

  return (
    <div className="flex flex-col gap-5">
      <div>
        <h1 className="text-2xl font-bold text-slate-900">秘密の項目を登録する</h1>
        <p className="mt-1 text-sm text-slate-600">
          グループ「{props.group.name}」の項目です。登録した秘密の値は、あとから画面に表示しません。変えるときは差し替えます。
        </p>
      </div>
      <form aria-label="秘密の項目の登録" className="flex flex-col gap-5 rounded-lg border border-slate-200 bg-white p-5" onSubmit={onSubmit}>
        <label className="text-sm">
          <span className="mb-1 block font-medium">名前</span>
          <input className={input} type="text" value={name} onChange={(e) => setName(e.target.value)} />
          {errors.name && <span className="text-xs text-red-600">{errors.name}</span>}
        </label>
        <label className="text-sm">
          <span className="mb-1 block font-medium">タグ（任意）</span>
          <span className="mb-1 block text-xs text-slate-500">「,」か「、」で区切ります。探すときに使います。</span>
          <input className={input} type="text" value={tags} onChange={(e) => setTags(e.target.value)} />
          {tagErrors.map(([f, m]) => (
            <span key={f} className="block text-xs text-red-600">
              {f === "tags" ? m : `${Number(f.slice(5)) + 1} 番目のタグ：${m}`}
            </span>
          ))}
        </label>

        <fieldset className="flex flex-col gap-2 text-sm">
          <legend className="mb-1 font-medium">使い方</legend>
          {usages.map((u) => (
            <label key={u.value} className="flex items-start gap-2">
              <input type="radio" name="usage" className="mt-1" checked={usage === u.value} onChange={() => setUsage(u.value)} />
              <span>
                <span className="font-medium">{u.label}</span>
                <span className="block text-xs text-slate-500">{u.description}</span>
              </span>
            </label>
          ))}
          {errors.usage && <span className="text-xs text-red-600">{errors.usage}</span>}
        </fieldset>

        <fieldset className="flex flex-col gap-2 text-sm">
          <legend className="mb-1 font-medium">種類</legend>
          {secretKinds.map((k) => (
            <label key={k.value} className="flex items-start gap-2">
              <input type="radio" name="kind" className="mt-1" checked={kind === k.value} onChange={() => chooseKind(k.value)} />
              <span>
                <span className="font-medium">{k.label}</span>
                <span className="block text-xs text-slate-500">{k.description}</span>
              </span>
            </label>
          ))}
          {errors.kind && <span className="text-xs text-red-600">{errors.kind}</span>}
        </fieldset>

        {fixed ? (
          <>
            <F_Secrets_KindFields
              list="attributes"
              legend="属性"
              note="秘密でない欄です。一覧や詳細に表示します。"
              fields={fixed.attributes}
              values={kindAttributes}
              onChange={setKindAttributes}
              errors={errors}
            />
            <F_Secrets_KindFields
              list="secrets"
              legend="秘密の値"
              note="登録したら、値は表示しません。"
              fields={fixed.secrets}
              values={kindSecrets}
              onChange={setKindSecrets}
              errors={errors}
            />
          </>
        ) : (
          <>
            <F_Secrets_FieldRows
              list="attributes"
              legend="属性（任意）"
              note="秘密でない欄です（接続先やユーザー名など）。一覧や詳細に表示します。名前は英小文字で始め、英小文字・数字・_ だけ。"
              rows={attributes}
              onChange={setAttributes}
              errors={errors}
            />
            <F_Secrets_FieldRows
              list="secrets"
              legend="秘密の値"
              note="トークンやパスワードなど、1 つ以上。名前は英小文字で始め、英小文字・数字・_ だけ。登録したら、欄の名前も値も表示しません。"
              rows={secrets}
              onChange={setSecrets}
              errors={errors}
            />
          </>
        )}
        <F_Secrets_ExpiresAt note="秘密が使えなくなる日時です（トークンの有効期限など）。" value={expiresAt} onChange={setExpiresAt} error={errors.expires_at} />

        {message && (
          <p role="alert" className="whitespace-pre-line text-sm text-red-600">
            {message}
          </p>
        )}
        <div className="flex justify-end gap-2">
          <button type="button" onClick={props.onCancel} className="rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm hover:bg-slate-100">
            やめる
          </button>
          <button
            type="submit"
            disabled={sending}
            className="rounded-md bg-sky-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-sky-700 disabled:opacity-50"
          >
            登録する
          </button>
        </div>
      </form>
    </div>
  );
}
