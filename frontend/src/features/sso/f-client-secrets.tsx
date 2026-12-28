import { useState } from "react";
import { displayTime } from "@/features/app-approvals/display-time";
import { describeApiError } from "@/features/common/api-error";
import {
  issueClientSecret,
  removeClientSecret,
  setClientSecretActive,
} from "./requests";
import { TClientSecret, TIssuedClientSecret } from "./types";

const input =
  "w-full rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm";
const small =
  "rounded-md border border-slate-300 bg-white px-2 py-1 text-xs hover:bg-slate-100 disabled:opacity-50";

const status = (s: TClientSecret) =>
  new Date(s.expires_at) <= new Date()
    ? "期限切れ"
    : s.active
      ? "有効"
      : "無効";

// The client_secrets of a confidential app (ADR-010 §1.1): up to five unexpired at once, so that a new
// one can be put in place before the old one stops. The value is shown once, when issued.
export default function F_SSO_ClientSecrets(props: {
  appId: string;
  secrets: TClientSecret[];
  owns: boolean;
  onChanged: () => void;
}) {
  const [issuing, setIssuing] = useState(false);
  const [issued, setIssued] = useState<TIssuedClientSecret | null>(null);
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);

  const run = async (action: () => Promise<unknown>) => {
    setMessage("");
    setBusy(true);
    try {
      await action();
      props.onChanged();
    } catch (err) {
      setMessage(describeApiError(err, { withFields: true }).message);
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="flex flex-col gap-3">
      {issued && (
        <div
          role="status"
          aria-label="発行した client_secret"
          className="rounded-md border border-amber-300 bg-amber-50 p-3 text-sm"
        >
          <p className="font-medium">
            「{issued.name}」の client_secret
            です。この画面でしか見られません。アプリの設定に入れてから閉じてください。
          </p>
          <p className="mt-2 break-all rounded bg-white px-2 py-1 font-mono">
            {issued.value}
          </p>
          <button
            type="button"
            className={`${small} mt-2`}
            onClick={() => setIssued(null)}
          >
            閉じる
          </button>
        </div>
      )}
      {props.secrets.length === 0 ? (
        <p className="text-sm text-slate-500">
          client_secret はまだありません。アプリがトークンを取るには、1
          つ要ります。
        </p>
      ) : (
        <table aria-label="client_secret" className="w-full text-left text-sm">
          <thead className="text-xs text-slate-500">
            <tr>
              <th className="py-1 font-normal">名前</th>
              <th className="py-1 font-normal">状態</th>
              <th className="py-1 font-normal">期限</th>
              {props.owns && <th className="py-1 font-normal" />}
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-100">
            {props.secrets.map((s) => (
              <tr key={s.id}>
                <td className="py-1.5 pr-4">{s.name}</td>
                <td className="py-1.5 pr-4">{status(s)}</td>
                <td className="whitespace-nowrap py-1.5 pr-4">
                  {displayTime(s.expires_at)}
                </td>
                {props.owns && (
                  <td className="flex justify-end gap-2 py-1.5">
                    <button
                      type="button"
                      className={small}
                      disabled={busy}
                      onClick={() =>
                        run(() =>
                          setClientSecretActive(props.appId, s.id, !s.active),
                        )
                      }
                    >
                      {s.active
                        ? `「${s.name}」を無効にする`
                        : `「${s.name}」を有効に戻す`}
                    </button>
                    <button
                      type="button"
                      className={`${small} text-red-700`}
                      disabled={busy}
                      onClick={() =>
                        window.confirm(
                          `client_secret「${s.name}」を消します。この値を使うアプリは、トークンを取れなくなります。`,
                        ) && run(() => removeClientSecret(props.appId, s.id))
                      }
                    >
                      {`「${s.name}」を消す`}
                    </button>
                  </td>
                )}
              </tr>
            ))}
          </tbody>
        </table>
      )}
      {message && (
        <p role="alert" className="whitespace-pre-line text-sm text-red-600">
          {message}
        </p>
      )}
      {props.owns &&
        (issuing ? (
          <IssueForm
            onIssued={(s) => {
              setIssuing(false);
              setIssued(s);
              props.onChanged();
            }}
            appId={props.appId}
            onCancel={() => setIssuing(false)}
          />
        ) : (
          <div>
            <button
              type="button"
              className={small}
              onClick={() => setIssuing(true)}
            >
              client_secret を発行する
            </button>
          </div>
        ))}
    </div>
  );
}

function IssueForm(props: {
  appId: string;
  onIssued: (s: TIssuedClientSecret) => void;
  onCancel: () => void;
}) {
  const [name, setName] = useState("");
  const [days, setDays] = useState("365");
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [message, setMessage] = useState("");
  const [sending, setSending] = useState(false);

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setErrors({});
    setMessage("");
    setSending(true);
    try {
      props.onIssued(
        (
          await issueClientSecret(props.appId, {
            name,
            expires_in_days: Number(days),
          })
        ).data,
      );
    } catch (err) {
      const described = describeApiError(err);
      setErrors(described.fields);
      if (!described.fields.name && !described.fields.expires_in_days)
        setMessage(describeApiError(err, { withFields: true }).message);
    } finally {
      setSending(false);
    }
  };

  return (
    <form
      aria-label="client_secret の発行"
      className="flex flex-col gap-3 rounded-md border border-slate-200 p-3"
      onSubmit={submit}
    >
      <label className="text-sm">
        <span className="mb-1 block font-medium">名前</span>
        <span className="mb-1 block text-xs text-slate-500">
          どこで使うか分かる名前（例：本番、検証）。
        </span>
        <input
          className={input}
          type="text"
          value={name}
          onChange={(e) => setName(e.target.value)}
        />
        {errors.name && (
          <span className="text-xs text-red-600">{errors.name}</span>
        )}
      </label>
      <label className="text-sm">
        <span className="mb-1 block font-medium">期限（日。1〜730）</span>
        <input
          className={input}
          type="number"
          min={1}
          max={730}
          value={days}
          onChange={(e) => setDays(e.target.value)}
        />
        {errors.expires_in_days && (
          <span className="text-xs text-red-600">{errors.expires_in_days}</span>
        )}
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
          発行する
        </button>
      </div>
    </form>
  );
}
