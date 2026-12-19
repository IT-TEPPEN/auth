import { useState } from "react";
import { UI_Card_Section } from "@/ui/card";
import { useGroupAbilities } from "./abilities";
import { F_Groups_MyRoleBadge } from "./badges";
import F_Groups_DeleteButton from "./f-group-delete-button";
import F_Groups_EditForm from "./f-group-edit-form";
import F_Groups_Members from "./f-group-members";
import F_Groups_SystemUsers from "./f-group-system-users";
import F_Secrets_OfGroup from "@/features/secrets/f-secrets-of-group";
import F_Groups_Error from "./f-groups-error";
import { useSWRGroup } from "./requests";
import { TGroup } from "./types";

const displayTime = (at: string) => new Date(at).toLocaleString();

export default function F_Groups_Detail(props: { id: string }) {
  const { data: group, error } = useSWRGroup(props.id);

  if (error) return <F_Groups_Error error={error} />;
  if (!group) return <></>;
  return <Loaded group={group} />;
}

function Loaded({ group }: { group: TGroup }) {
  const abilities = useGroupAbilities(group);
  const [editing, setEditing] = useState(false);
  const [deleteError, setDeleteError] = useState("");

  return (
    <div className="flex flex-col gap-5">
      {editing ? (
        <F_Groups_EditForm group={group} onClose={() => setEditing(false)} />
      ) : (
        <div className="flex flex-wrap items-start justify-between gap-4">
          <div>
            <div className="flex items-center gap-2">
              <h1 className="text-2xl font-bold text-slate-900">{group.name}</h1>
              <F_Groups_MyRoleBadge group={group} />
            </div>
            <dl className="mt-1 flex flex-wrap gap-x-5 gap-y-1 text-xs text-slate-500">
              <div className="flex gap-1">
                <dt>ID</dt>
                <dd className="font-mono">{group.id}</dd>
              </div>
              <div className="flex gap-1">
                <dt>作成</dt>
                <dd>{displayTime(group.created_at)}</dd>
              </div>
              <div className="flex gap-1">
                <dt>更新</dt>
                <dd>{displayTime(group.updated_at)}</dd>
              </div>
            </dl>
            {group.description && <p className="mt-3 text-sm text-slate-700">{group.description}</p>}
          </div>
          {abilities.manages && (
            <div className="flex gap-2">
              <button
                type="button"
                className="rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm hover:bg-slate-100"
                onClick={() => setEditing(true)}
              >
                変える
              </button>
              <F_Groups_DeleteButton group={group} onError={setDeleteError} />
            </div>
          )}
        </div>
      )}
      {deleteError && (
        <p role="alert" className="text-sm text-red-600">
          {deleteError}
        </p>
      )}

      <div className="grid gap-5 lg:grid-cols-2">
        <UI_Card_Section
          title="メンバー"
          description="グループの秘密情報を使える人です。管理者は、グループを変えられます。有効な管理者がいなくなるようには外せません。"
        >
          <F_Groups_Members group={group} abilities={abilities} />
        </UI_Card_Section>

        <UI_Card_Section
          title="システムユーザー"
          description="グループの秘密情報を使えるプログラムです。1 つのグループにだけ入れます。入れられるのは、あなたが管理者のシステムユーザーです。"
        >
          <F_Groups_SystemUsers group={group} abilities={abilities} />
        </UI_Card_Section>
      </div>

      <F_Secrets_OfGroup group={group} abilities={abilities} />
    </div>
  );
}
