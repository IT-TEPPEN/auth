import { useEffect, useState } from "react";
import { Link, Navigate, useNavigate } from "react-router";
import { describeApiError } from "@/features/common/api-error";
import { TGroupAbilities } from "@/features/groups/abilities";
import { TGroup } from "@/features/groups/types";
import { UI_Card_Section } from "@/ui/card";
import { F_Secrets_ExpiryBadge, F_Secrets_RotationBadge, F_Secrets_StatusBadge, F_Secrets_Tags, F_Secrets_UsageBadge } from "./badges";
import { daysLeft, displayTime, rotationIntervalLabel, rotationIntervals, usageLabel, usages } from "./usages";
import { useSecretChange } from "./change";
import F_Secrets_ReplaceForm from "./f-secret-replace-form";
import F_Secrets_Shares from "./f-secret-shares";
import { useGroupNames } from "./group-names";
import { groupToOpenIn, secretPath } from "./paths";
import { changeRotationInterval, changeSecretUsage, deleteSecret, rotateSecret, setSecretActive, useRefreshSecrets, useSWRSecret, useSWRSecretKinds } from "./requests";
import { sshFingerprint } from "./ssh-keys";
import { TSecret, TSecretUsage } from "./types";

const button = "rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm hover:bg-slate-100 disabled:opacity-50";

// An item beside its group. Members replace the secret; managers change the rest (ADR-016 §4). Beside a
// group it is shared with, it is only read; that group's managers may remove the share (§7).
export default function F_Secrets_Detail(props: { id: string; group: TGroup; abilities: TGroupAbilities }) {
  const { data: secret, error } = useSWRSecret(props.id);
  const groups = useGroupNames();

  if (error) {
    return (
      <p role="alert" className="text-red-600">
        {describeApiError(error).message}
      </p>
    );
  }
  if (!secret) return <></>;
  // An item opens beside its own group or a group it is shared with, whichever the path named.
  const sharedHere = secret.shares.some((s) => s.group_id === props.group.id);
  if (secret.group_id !== props.group.id && !sharedHere) return <Navigate to={secretPath(secret, groupToOpenIn(secret, groups.ids))} replace />;
  return <Loaded secret={secret} group={props.group} abilities={props.abilities} />;
}

function Loaded(props: { secret: TSecret; group: TGroup; abilities: TGroupAbilities }) {
  const { secret, group } = props;
  const owns = secret.group_id === group.id;
  // Beside a group it is shared with, the group's abilities say nothing about the item itself.
  const abilities = owns ? props.abilities : { ...props.abilities, member: false, manages: false };
  const owner = useGroupNames().name(secret.group_id);
  const [replacing, setReplacing] = useState(false);
  const { data: kinds } = useSWRSecretKinds();
  const kind = kinds?.find((k) => k.kind === secret.kind);
  const { run, error: rotateError, sending: rotating } = useSecretChange(secret.id);
  const publicKeys = (kind?.fields?.attributes ?? []).filter((f) => f.format === "ssh_public_key").map((f) => f.name);

  const onRotate = () => {
    if (
      confirm(
        `「${secret.name}」のパスワードを、新しいものに入れ替えますか。\n今のパスワードは、すぐに使えなくなります。認証アプリから取り出さず、設定ファイルなどに書いて使っているアプリは、つながらなくなります。`
      )
    )
      run(() => rotateSecret(secret.id));
  };

  return (
    <div className="flex flex-col gap-5">
      <div>
        <Link to={`/groups/${group.id}`} className="text-sm text-sky-700 hover:underline">
          ← {group.name}
        </Link>
        <div className="mt-2 flex flex-wrap items-center gap-2">
          <h1 className="text-2xl font-bold text-slate-900">{secret.name}</h1>
          <F_Secrets_UsageBadge usage={secret.usage} />
          <F_Secrets_StatusBadge secret={secret} />
          <F_Secrets_ExpiryBadge secret={secret} />
          <F_Secrets_RotationBadge secret={secret} />
        </div>
        <dl className="mt-1 flex flex-wrap gap-x-5 gap-y-1 text-xs text-slate-500">
          <div className="flex gap-1">
            <dt>種類</dt>
            <dd>{kind?.label ?? secret.kind}</dd>
          </div>
          <div className="flex gap-1">
            <dt>ID</dt>
            <dd className="font-mono">{secret.id}</dd>
          </div>
          <div className="flex gap-1">
            <dt>登録</dt>
            <dd>{displayTime(secret.created_at)}</dd>
          </div>
          <div className="flex gap-1">
            <dt>更新</dt>
            <dd>{displayTime(secret.updated_at)}</dd>
          </div>
        </dl>
        {secret.tags.length > 0 && (
          <div className="mt-2 flex flex-wrap gap-1">
            <F_Secrets_Tags tags={secret.tags} />
          </div>
        )}
        {!owns && (
          <p className="mt-3 rounded-md bg-violet-50 px-3 py-2 text-sm text-violet-900">
            「{owner}」から共有された項目です。このグループのシステムユーザーが使えます。項目を変えられるのは、持ち主のグループだけです。
          </p>
        )}
        {secret.status === "suspended" && (
          <p className="mt-3 rounded-md bg-amber-50 px-3 py-2 text-sm text-amber-900">停止中です。再開するまで、だれも使えません。</p>
        )}
      </div>

      <div className="grid gap-5 lg:grid-cols-2">
        <UI_Card_Section title="属性" description="秘密でない欄です。">
          {Object.keys(secret.attributes).length === 0 ? (
            <p className="text-sm text-slate-500">属性はありません。</p>
          ) : (
            <dl aria-label="属性" className="flex flex-col divide-y divide-slate-100 text-sm">
              {Object.entries(secret.attributes).map(([k, v]) => (
                <div key={k} className="flex gap-4 py-1.5">
                  <dt className="w-1/3 shrink-0 font-mono text-slate-500">{k}</dt>
                  <dd className="min-w-0 break-all">
                    {v}
                    {publicKeys.includes(k) && <F_Secrets_Fingerprint publicKey={v} />}
                  </dd>
                </div>
              ))}
            </dl>
          )}
        </UI_Card_Section>

        <UI_Card_Section
          title="秘密の値"
          description="値は表示しません。"
          action={
            abilities.member &&
            !replacing && (
              <div className="flex shrink-0 flex-wrap justify-end gap-2">
                {kind?.rotatable && secret.status === "active" && (
                  <button type="button" className={button} disabled={rotating} onClick={onRotate}>
                    {rotating ? "入れ替えています…" : "今すぐ入れ替える"}
                  </button>
                )}
                <button type="button" className={button} disabled={rotating} onClick={() => setReplacing(true)}>
                  差し替える
                </button>
              </div>
            )
          }
        >
          {rotateError && !replacing && (
            <p role="alert" className="mb-3 whitespace-pre-line text-sm text-red-600">
              {rotateError}
            </p>
          )}
          {replacing ? (
            <F_Secrets_ReplaceForm secret={secret} onClose={() => setReplacing(false)} />
          ) : (
            <dl className="flex flex-col gap-1 text-sm">
              <div className="flex gap-4">
                <dt className="w-1/3 shrink-0 text-slate-500">版</dt>
                <dd>{secret.version}</dd>
              </div>
              <div className="flex gap-4">
                <dt className="w-1/3 shrink-0 text-slate-500">期限</dt>
                <dd>
                  {secret.expires_at ? displayTime(secret.expires_at) : "なし"}
                  {secret.expiry === "expiring" && secret.expires_at && <span className="ml-2 text-amber-700">あと {daysLeft(secret.expires_at)} 日</span>}
                </dd>
              </div>
              {kind?.rotatable && (
                <div className="flex gap-4">
                  <dt className="w-1/3 shrink-0 text-slate-500">自動の入れ替え</dt>
                  <dd>
                    {rotationIntervalLabel(secret.rotation_interval_days)}
                    {secret.next_rotation_at && <span className="ml-2 text-slate-500">{nextRotationText(secret, secret.next_rotation_at)}</span>}
                  </dd>
                </div>
              )}
              {secret.rotation_failed_at && !rotateError && (
                <p className="mt-2 rounded-md bg-red-50 px-3 py-2 text-red-900">
                  {displayTime(secret.rotation_failed_at)} の入れ替えに失敗しました。接続先につながるか、今のパスワードが正しいかを確かめて、「今すぐ入れ替える」を押してください。
                  {secret.next_rotation_at && new Date(secret.next_rotation_at) <= new Date() && "自動の入れ替えは、次の日にもう一度試みます。"}
                </p>
              )}
            </dl>
          )}
        </UI_Card_Section>
      </div>

      <F_Secrets_Shares secret={secret} group={group} managesItem={abilities.manages} managesGroup={props.abilities.manages} />

      {abilities.manages && <ManagerActions secret={secret} group={group} rotatable={kind?.rotatable ?? false} />}
    </div>
  );
}

function nextRotationText(secret: TSecret, next: string): string {
  if (secret.status === "suspended") return "再開するまで入れ替えません";
  return new Date(next) > new Date() ? `次は ${new Date(next).toLocaleDateString()}` : "次の朝 9 時台に入れ替えます";
}

function ManagerActions(props: { secret: TSecret; group: TGroup; rotatable: boolean }) {
  const { secret, group } = props;
  const navigate = useNavigate();
  const refreshSecrets = useRefreshSecrets();
  const { run, error, sending } = useSecretChange(secret.id);
  const [usage, setUsage] = useState<TSecretUsage>(secret.usage);
  const [rotationInterval, setRotationInterval] = useState(secret.rotation_interval_days);
  const [deleteError, setDeleteError] = useState("");

  const onChangeUsage = () => {
    if (usage === "shown" && !confirm(`「${secret.name}」を ${usageLabel("shown")} に変えますか。グループのメンバーが値を見られるようになります。`)) return;
    run(() => changeSecretUsage(secret.id, usage));
  };
  const onChangeInterval = () => {
    if (
      secret.rotation_interval_days === null &&
      !confirm(
        `「${secret.name}」のパスワードを、${rotationIntervalLabel(rotationInterval)}に自動で入れ替えますか。\n前に変えてから、もうその日数がたっていれば、次の朝に入れ替えます。\n認証アプリから取り出さず、設定ファイルなどに書いて使っているアプリは、入れ替えるとつながらなくなります。`
      )
    )
      return;
    run(() => changeRotationInterval(secret.id, rotationInterval));
  };
  const onDelete = async () => {
    if (!confirm(`「${secret.name}」を削除しますか。秘密の値も、すぐ前の版も消え、元に戻せません。`)) return;
    setDeleteError("");
    try {
      await deleteSecret(secret.id);
      await refreshSecrets();
      navigate(`/groups/${group.id}`);
    } catch (err) {
      setDeleteError(describeApiError(err).message);
    }
  };

  return (
    <UI_Card_Section title="管理" description="グループの管理者だけができます。">
      <div className="flex flex-col gap-4">
        <div className="flex flex-wrap items-center gap-2">
          <select
            aria-label="使い方"
            className="rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm"
            value={usage}
            onChange={(e) => setUsage(e.target.value as TSecretUsage)}
          >
            {usages.map((u) => (
              <option key={u.value} value={u.value}>
                {u.label}
              </option>
            ))}
          </select>
          <button type="button" className={button} disabled={sending || usage === secret.usage} onClick={onChangeUsage}>
            使い方を変える
          </button>
        </div>
        {props.rotatable && (
          <div className="flex flex-wrap items-center gap-2">
            <select
              aria-label="自動の入れ替え"
              className="rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm"
              value={rotationInterval ?? ""}
              onChange={(e) => setRotationInterval(e.target.value === "" ? null : Number(e.target.value))}
            >
              {rotationIntervals.map((days) => (
                <option key={days ?? ""} value={days ?? ""}>
                  {days === null ? "自動では入れ替えない" : `${rotationIntervalLabel(days)}に入れ替える`}
                </option>
              ))}
            </select>
            <button type="button" className={button} disabled={sending || rotationInterval === secret.rotation_interval_days} onClick={onChangeInterval}>
              間隔を変える
            </button>
          </div>
        )}
        <div className="flex flex-wrap gap-2">
          {secret.status === "active" ? (
            <button type="button" className={button} disabled={sending} onClick={() => run(() => setSecretActive(secret.id, false))}>
              停止する
            </button>
          ) : (
            <button type="button" className={button} disabled={sending} onClick={() => run(() => setSecretActive(secret.id, true))}>
              再開する
            </button>
          )}
          <button
            type="button"
            className="rounded-md border border-red-300 bg-white px-3 py-1.5 text-sm text-red-700 hover:bg-red-50"
            onClick={onDelete}
          >
            削除する
          </button>
        </div>
        {(error || deleteError) && (
          <p role="alert" className="whitespace-pre-line text-sm text-red-600">
            {error || deleteError}
          </p>
        )}
      </div>
    </UI_Card_Section>
  );
}

// People compare a host key by its fingerprint, as ssh shows it on a first connection.
function F_Secrets_Fingerprint(props: { publicKey: string }) {
  const [fingerprint, setFingerprint] = useState<string | null>(null);
  useEffect(() => {
    let current = true;
    sshFingerprint(props.publicKey).then((f) => current && setFingerprint(f));
    return () => {
      current = false;
    };
  }, [props.publicKey]);
  if (!fingerprint) return <></>;
  return <span className="mt-1 block font-mono text-xs text-slate-500">指紋 {fingerprint}</span>;
}
