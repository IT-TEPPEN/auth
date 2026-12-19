import { useState } from "react";
import { useNavigate } from "react-router";
import { describeApiError } from "@/features/common/api-error";
import { deleteGroup, useRefreshGroups } from "./requests";
import { TGroup } from "./types";

export default function F_Groups_DeleteButton(props: { group: TGroup; onError: (message: string) => void }) {
  const { group } = props;
  const navigate = useNavigate();
  const refreshGroups = useRefreshGroups();
  const [sending, setSending] = useState(false);

  const onClick = async () => {
    if (!confirm(`グループ「${group.name}」を消しますか。元に戻せません。\nメンバーとシステムユーザーは、グループの秘密情報を使えなくなります。`)) return;
    setSending(true);
    try {
      await deleteGroup(group.id);
      await refreshGroups();
      navigate("/groups");
    } catch (err) {
      props.onError(describeApiError(err).message);
      setSending(false);
    }
  };

  return (
    <button
      type="button"
      className="rounded-md border border-red-300 bg-white px-3 py-1.5 text-sm text-red-700 hover:bg-red-50 disabled:opacity-50"
      disabled={sending}
      onClick={onClick}
    >
      消す
    </button>
  );
}
