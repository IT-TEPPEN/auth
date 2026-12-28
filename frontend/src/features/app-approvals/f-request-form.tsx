import { useState } from "react";
import { TApp } from "@/features/apps/types";
import { describeApiError } from "@/features/common/api-error";
import { ReplacesKeyNote } from "./facts";
import { keyPath } from "./key-path";
import { requestAppApproval } from "./requests";

const input = "w-full rounded-md border border-slate-300 bg-white px-3 py-1.5 font-mono text-sm";

// An owner requests the approval of their app (ADR-026 §8).
export default function F_AppApprovals_RequestForm(props: { app: TApp; onRequested: () => void }) {
  const { app } = props;
  const [repositoryUrl, setRepositoryUrl] = useState(app.approval_request?.repository_url ?? app.approval?.repository_url ?? "");
  const [publicKey, setPublicKey] = useState("");
  const [errors, setErrors] = useState<{ message?: string; fields?: Record<string, string> }>({});
  const [sending, setSending] = useState(false);
  const pastes = app.url === "";

  const send = async () => {
    setErrors({});
    setSending(true);
    try {
      await requestAppApproval(app.id, { repository_url: repositoryUrl.trim(), ...(pastes && { public_key: publicKey.trim() }) });
      props.onRequested();
    } catch (err) {
      const { message, fields } = describeApiError(err);
      setErrors(Object.keys(fields).length > 0 ? { fields } : { message });
      setSending(false);
    }
  };

  return (
    <form
      className="flex flex-col gap-4 text-sm"
      onSubmit={(e) => {
        e.preventDefault();
        send();
      }}
    >
      {app.approval && <ReplacesKeyNote thumbprint={app.approval.key_thumbprint} />}
      {pastes ? (
        <label>
          <span className="mb-1 block font-medium">公開鍵（JWK）</span>
          <textarea
            className={input}
            rows={4}
            placeholder='{"kty":"EC","crv":"P-256","x":"…","y":"…"}'
            value={publicKey}
            onChange={(e) => setPublicKey(e.target.value)}
          />
          {errors.fields?.public_key && <span className="block text-xs text-red-600">{errors.fields.public_key}</span>}
          <span className="mt-1 block text-xs text-slate-500">
            このアプリには URL がないので、アプリが作った公開鍵を貼ります。自分のアプリが表示したものだけを貼ってください。
          </span>
        </label>
      ) : (
        <div>
          <p className="font-medium">公開鍵を取る場所</p>
          <p className="mt-1 break-all font-mono text-xs">{app.url + keyPath}</p>
          <p className="mt-1 text-xs text-slate-500">
            申し込むと、認証アプリがここから公開鍵を取ります。先にアプリで鍵を作っておいてください。
          </p>
        </div>
      )}
      <label>
        <span className="mb-1 block font-medium">リポジトリの URL</span>
        <input
          className={input}
          type="text"
          inputMode="url"
          placeholder="https://"
          value={repositoryUrl}
          onChange={(e) => setRepositoryUrl(e.target.value)}
        />
        {errors.fields?.repository_url && <span className="block text-xs text-red-600">{errors.fields.repository_url}</span>}
        <span className="mt-1 block text-xs text-slate-500">
          管理者がソースコードを見て判断します。管理者が読めるようにしておいてください。社内にコードがないアプリは、配布元のページの URL
          を入れます。
        </span>
      </label>
      {errors.message && (
        <p role="alert" className="text-red-600">
          {errors.message}
        </p>
      )}
      <button
        type="submit"
        disabled={sending || !repositoryUrl.trim() || (pastes && !publicKey.trim())}
        className="self-start rounded-md bg-sky-600 px-3 py-1.5 font-medium text-white hover:bg-sky-700 disabled:opacity-50"
      >
        {sending ? "申し込んでいます…" : "申し込む"}
      </button>
    </form>
  );
}
