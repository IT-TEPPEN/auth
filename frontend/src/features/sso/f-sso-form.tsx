import { useState } from "react";
import { AxiosResponse } from "axios";
import { describeApiError } from "@/features/common/api-error";
import { clientTypeLabel } from "./labels";
import { TSSOSettings, TSSOValues } from "./types";

const input =
  "w-full rounded-md border border-slate-300 bg-white px-3 py-1.5 font-mono text-sm";

// One URL a line; the API checks each one, and names it by its place in the list (redirect_uris.0).
const lines = (text: string) =>
  text
    .split("\n")
    .map((l) => l.trim())
    .filter((l) => l !== "");

// Creates or changes the SSO settings. The lists sent replace the lists.
export default function F_SSO_Form(props: {
  label: string;
  submitLabel: string;
  initial: TSSOValues;
  send: (values: TSSOValues) => Promise<AxiosResponse<TSSOSettings>>;
  onSaved: (settings: TSSOSettings) => void;
  onCancel: () => void;
}) {
  const [clientType, setClientType] = useState(props.initial.client_type);
  const [redirects, setRedirects] = useState(
    props.initial.redirect_uris.join("\n"),
  );
  const [postLogouts, setPostLogouts] = useState(
    props.initial.post_logout_redirect_uris.join("\n"),
  );
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [message, setMessage] = useState("");
  const [sending, setSending] = useState(false);

  const listErrors = (field: string, sent: string[]) =>
    Object.entries(errors)
      .filter(([k]) => k === field || k.startsWith(`${field}.`))
      .map(([k, text]) =>
        k === field
          ? text
          : `${sent[Number(k.slice(field.length + 1))] ?? ""}: ${text}`,
      );

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setMessage("");
    setErrors({});
    setSending(true);
    const values = {
      client_type: clientType,
      redirect_uris: lines(redirects),
      post_logout_redirect_uris: lines(postLogouts),
    };
    try {
      props.onSaved((await props.send(values)).data);
    } catch (err) {
      const described = describeApiError(err);
      const known = Object.keys(described.fields).filter((k) =>
        /^(client_type|redirect_uris|post_logout_redirect_uris)(\.|$)/.test(k),
      );
      setErrors(described.fields);
      if (known.length === 0)
        setMessage(describeApiError(err, { withFields: true }).message);
    } finally {
      setSending(false);
    }
  };
  const sentRedirects = lines(redirects);
  const sentPostLogouts = lines(postLogouts);

  return (
    <form
      aria-label={props.label}
      className="flex flex-col gap-4"
      onSubmit={submit}
    >
      <fieldset className="flex flex-col gap-1 text-sm">
        <legend className="mb-1 font-medium">種類（client_type）</legend>
        {(Object.keys(clientTypeLabel) as TSSOValues["client_type"][]).map(
          (t) => (
            <label key={t} className="flex items-center gap-2">
              <input
                type="radio"
                name="client_type"
                value={t}
                checked={clientType === t}
                onChange={() => setClientType(t)}
              />
              {clientTypeLabel[t]}
            </label>
          ),
        )}
        {errors.client_type && (
          <span className="text-xs text-red-600">{errors.client_type}</span>
        )}
        {props.initial.client_type === "confidential" &&
          clientType === "public" && (
            <span className="text-xs text-amber-700">
              public に変えると、client_secret はすべて消えます。
            </span>
          )}
      </fieldset>
      <label className="text-sm">
        <span className="mb-1 block font-medium">
          サインインの戻り先（redirect_uris）
        </span>
        <span className="mb-1 block text-xs text-slate-500">
          1 行に 1 つ、10 個まで。完全に一致する URL だけに戻します。public
          のアプリは https だけです。
        </span>
        <textarea
          className={input}
          rows={3}
          value={redirects}
          onChange={(e) => setRedirects(e.target.value)}
        />
        {listErrors("redirect_uris", sentRedirects).map((t) => (
          <span key={t} className="block text-xs text-red-600">
            {t}
          </span>
        ))}
      </label>
      <label className="text-sm">
        <span className="mb-1 block font-medium">
          サインアウトの戻り先（post_logout_redirect_uris、任意）
        </span>
        <span className="mb-1 block text-xs text-slate-500">
          1 行に 1 つ、10 個まで。
        </span>
        <textarea
          className={input}
          rows={2}
          value={postLogouts}
          onChange={(e) => setPostLogouts(e.target.value)}
        />
        {listErrors("post_logout_redirect_uris", sentPostLogouts).map((t) => (
          <span key={t} className="block text-xs text-red-600">
            {t}
          </span>
        ))}
      </label>
      {message && (
        <p role="alert" className="whitespace-pre-line text-sm text-red-600">
          {message}
        </p>
      )}
      <div className="flex justify-end gap-2">
        <button
          type="button"
          onClick={props.onCancel}
          className="rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm hover:bg-slate-100"
        >
          やめる
        </button>
        <button
          type="submit"
          disabled={sending}
          className="rounded-md bg-sky-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-sky-700 disabled:opacity-50"
        >
          {props.submitLabel}
        </button>
      </div>
    </form>
  );
}
