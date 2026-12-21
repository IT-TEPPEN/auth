import { useState } from "react";
import { describeApiError } from "@/features/common/api-error";
import { F_Secrets_ExpiresAt, F_Secrets_FieldRows, F_Secrets_KindFields } from "./fields";
import { kindValuesToSend, shownUnderInputs, TFieldRow, toExpiresAt, toRecord } from "./form-values";
import { replaceSecret, useRefreshSecrets, useSWRSecret, useSWRSecretKinds } from "./requests";
import { TSecret } from "./types";

// The new version takes every field anew: the old ones are not shown, not even their names, unless the
// kind fixes them.
export default function F_Secrets_ReplaceForm(props: { secret: TSecret; onClose: () => void }) {
  const { secret } = props;
  const { mutate } = useSWRSecret(secret.id);
  const refreshSecrets = useRefreshSecrets();
  const { data: kinds } = useSWRSecretKinds();
  const fixed = kinds?.find((k) => k.kind === secret.kind)?.fields?.secrets;
  const [secrets, setSecrets] = useState<TFieldRow[]>([{ name: "", value: "" }]);
  const [kindSecrets, setKindSecrets] = useState<Record<string, string>>({});
  const sent = fixed ? kindValuesToSend(fixed, kindSecrets) : toRecord(secrets);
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
      const { data } = await replaceSecret(secret.id, { secrets: sent, expires_at: toExpiresAt(expiresAt) });
      await mutate(data, { revalidate: false });
      refreshSecrets();
      props.onClose();
    } catch (err) {
      const { fields } = describeApiError(err);
      setErrors(fields);
      const placed = (f: string) => f === "secrets" || Object.keys(sent).some((n) => f === `secrets.${n}`);
      if (!shownUnderInputs(fields, placed)) setMessage(describeApiError(err, { withFields: true }).message);
      setSending(false);
    }
  };

  // Until the kinds are read, the form does not know which fields to show.
  if (!kinds) return <></>;
  return (
    <form aria-label="秘密の差し替え" className="flex flex-col gap-4" onSubmit={onSubmit}>
      {fixed ? (
        <F_Secrets_KindFields
          list="secrets"
          legend="新しい秘密の値"
          note={`差し替えると版 ${secret.version + 1} になり、すぐ前の版だけが残ります。`}
          fields={fixed}
          typed={kindSecrets}
          onChange={setKindSecrets}
          errors={errors}
        />
      ) : (
        <F_Secrets_FieldRows
          list="secrets"
          legend="新しい秘密の値"
          note={`すべての欄を入れ直してください（今の欄の名前も表示しません）。差し替えると版 ${secret.version + 1} になり、すぐ前の版だけが残ります。`}
          rows={secrets}
          onChange={setSecrets}
          errors={errors}
        />
      )}
      <F_Secrets_ExpiresAt note="秘密が使えなくなる日時です（トークンの有効期限など）。" value={expiresAt} onChange={setExpiresAt} error={errors.expires_at} />
      {message && (
        <p role="alert" className="whitespace-pre-line text-sm text-red-600">
          {message}
        </p>
      )}
      <div className="flex justify-end gap-2">
        <button type="button" onClick={props.onClose} className="rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm hover:bg-slate-100">
          やめる
        </button>
        <button
          type="submit"
          disabled={sending}
          className="rounded-md bg-sky-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-sky-700 disabled:opacity-50"
        >
          差し替える
        </button>
      </div>
    </form>
  );
}
