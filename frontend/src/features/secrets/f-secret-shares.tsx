import { useState } from "react";
import { useNavigate } from "react-router";
import { describeApiError } from "@/features/common/api-error";
import { TGroup } from "@/features/groups/types";
import { UI_Card_Section } from "@/ui/card";
import { useSecretChange } from "./change";
import { F_Secrets_ExpiresAt } from "./fields";
import { field, toExpiresAt } from "./form-values";
import { useGroupNames } from "./group-names";
import { shareSecret, unshareSecret, useRefreshSecrets } from "./requests";
import { TSecret, TSecretShare } from "./types";
import { displayTime } from "./usages";

const expired = (share: TSecretShare) => share.expires_at !== null && new Date(share.expires_at) <= new Date();

// The groups the item is shared with (ADR-016 §7). The owning group's managers share it and remove
// shares; beside a group it is shared with, that group's managers remove its share (decline it).
export default function F_Secrets_Shares(props: { secret: TSecret; group: TGroup; managesItem: boolean; managesGroup: boolean }) {
  const { secret, group } = props;
  const groups = useGroupNames();
  const navigate = useNavigate();
  const refreshSecrets = useRefreshSecrets();
  const { run, error, sending } = useSecretChange(secret.id);
  const [declineError, setDeclineError] = useState("");
  const removes = (share: TSecretShare) => props.managesItem || (share.group_id === group.id && props.managesGroup);

  const unshare = async (share: TSecretShare) => {
    if (!confirm(`「${groups.name(share.group_id)}」への共有を外しますか。そのグループのシステムユーザーは、この項目を使えなくなります。`)) return;
    if (share.group_id !== group.id) {
      run(() => unshareSecret(secret.id, share.group_id));
      return;
    }
    // Declined, the item is no longer the group's to see.
    setDeclineError("");
    try {
      await unshareSecret(secret.id, share.group_id);
      await refreshSecrets();
      navigate(`/groups/${group.id}`);
    } catch (err) {
      setDeclineError(describeApiError(err).message);
    }
  };

  return (
    <UI_Card_Section title="共有" description="共有したグループのシステムユーザーは、この項目を自分のグループの項目と同じように使えます。">
      <div className="flex flex-col gap-4">
        {secret.shares.length === 0 ? (
          <p className="text-sm text-slate-500">どのグループにも共有していません。</p>
        ) : (
          <ul aria-label="共有したグループ" className="flex flex-col divide-y divide-slate-100">
            {secret.shares.map((share) => (
              <li key={share.group_id} className="flex flex-wrap items-center justify-between gap-2 py-1.5">
                <span className="flex min-w-0 flex-wrap items-center gap-2">
                  <span className="text-sm">{groups.name(share.group_id)}</span>
                  <span className="font-mono text-xs text-slate-500">{share.group_id}</span>
                  {expired(share) && <span className="whitespace-nowrap rounded bg-amber-100 px-2 py-0.5 text-xs font-medium text-amber-800">期限切れ</span>}
                </span>
                <span className="flex shrink-0 items-center gap-3 text-xs text-slate-500">
                  <span>{share.expires_at ? `期限 ${displayTime(share.expires_at)}` : "期限なし"}</span>
                  {removes(share) && (
                    <button type="button" className="text-red-700 hover:underline disabled:opacity-50" disabled={sending} onClick={() => unshare(share)}>
                      共有を外す
                    </button>
                  )}
                </span>
              </li>
            ))}
          </ul>
        )}
        {(error || declineError) && (
          <p role="alert" className="whitespace-pre-line text-sm text-red-600">
            {error || declineError}
          </p>
        )}
        {props.managesItem && <ShareForm secret={secret} run={run} sending={sending} />}
      </div>
    </UI_Card_Section>
  );
}

function ShareForm(props: { secret: TSecret; run: ReturnType<typeof useSecretChange>["run"]; sending: boolean }) {
  const { secret } = props;
  const groups = useGroupNames();
  const [groupId, setGroupId] = useState("");
  const [expiresAt, setExpiresAt] = useState("");

  const onSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (await props.run(() => shareSecret(secret.id, groupId.trim(), { expires_at: toExpiresAt(expiresAt) }))) {
      setGroupId("");
      setExpiresAt("");
    }
  };

  return (
    <form aria-label="共有する" className="flex flex-col gap-3 border-t border-slate-100 pt-4" onSubmit={onSubmit}>
      <label className="text-sm">
        <span className="mb-1 block font-medium">共有するグループ</span>
        <span className="mb-1 block text-xs text-slate-500">
          グループの ID を入れます（入っていないグループの ID は、相手のグループの画面で見られます）。共有しているグループなら、期限だけが変わります。
        </span>
        <input
          className={`${field} w-full font-mono`}
          type="text"
          list="share-groups"
          placeholder="group-…"
          value={groupId}
          onChange={(e) => setGroupId(e.target.value)}
        />
        <datalist id="share-groups">
          {groups.ids
            .filter((id) => id !== secret.group_id)
            .map((id) => (
              <option key={id} value={id}>
                {groups.name(id)}
              </option>
            ))}
        </datalist>
      </label>
      <F_Secrets_ExpiresAt note="共有が使えなくなる日時です。過ぎても、外すまで一覧に残ります。" value={expiresAt} onChange={setExpiresAt} />
      <div className="flex justify-end">
        <button
          type="submit"
          disabled={props.sending || groupId.trim() === ""}
          className="rounded-md bg-sky-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-sky-700 disabled:opacity-50"
        >
          共有する
        </button>
      </div>
    </form>
  );
}
