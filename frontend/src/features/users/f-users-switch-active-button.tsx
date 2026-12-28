import { memo, useState } from "react";
import { useLogicSwitchActive } from "./logics";
import { describeApiError } from "@/features/common/api-error";
import { unmanagedLines, unmanagedOf } from "./requests";

type TProps = {
  userId: number;
  name: string;
  currentIsActive: boolean;
};

const F_Users_SwitchActiveButton = memo(function SwitchActiveButton({
  userId,
  name,
  currentIsActive,
}: TProps) {
  const { switchActive } = useLogicSwitchActive();
  const [sending, setSending] = useState(false);

  const onClick = () => {
    const message = currentIsActive
      ? `${name}さんを無効にしますか。\nサインインできなくなり、ほかのアプリでも新しいトークンを受け取れなくなります。発行済みのトークンは期限まで使えます。`
      : `${name}さんを有効に戻しますか。\n本人がもう一度サインインすれば使えます。`;
    if (!confirm(message)) return;

    setSending(true);
    switchActive(userId, !currentIsActive)
      .catch((err) => {
        // Only this user manages or owns some things: go on anyway, or leave it to the admin to add
        // another manager or owner first (ADR-013, ADR-022, ADR-026).
        const unmanaged = unmanagedOf(err);
        if (!unmanaged) throw err;
        if (
          !confirm(
            `${name}さんのほかに、有効な管理者や持ち主がいないものがあります。\n${unmanagedLines(unmanaged)}\n\n` +
              (unmanaged.systemUsers.length > 0
                ? "これらのシステムユーザーも止めます。止めたシステムユーザーは、アクセスキーでトークンを取れなくなります。" +
                  `${name}さんを有効に戻しても、止まったままです（管理者が確かめてから動かします）。\n`
                : "") +
              (unmanaged.groups.length > 0
                ? "これらのグループは、有効な管理者がいないまま残ります。管理者権限を持つユーザーが、あとから管理者を入れられます。\n"
                : "") +
              (unmanaged.apps.length > 0
                ? "これらのアプリは動いたまま、有効な持ち主がいなくなります。管理者権限を持つユーザーが、あとから持ち主を入れられます。\n"
                : "") +
              `\n${name}さんを無効にしますか。そうしたくない場合は、キャンセルして、先にほかの人を管理者や持ち主に追加してください。`
          )
        )
          return;
        return switchActive(userId, false, true);
      })
      .catch((err) => {
        alert(
          `${currentIsActive ? "無効化" : "有効化"}に失敗しました。\n${describeApiError(err).message}`
        );
      })
      .finally(() => setSending(false));
  };

  return (
    <button
      type="button"
      className="rounded border px-2 py-0.5 text-sm disabled:opacity-50"
      disabled={sending}
      onClick={onClick}
    >
      {currentIsActive ? "無効にする" : "有効に戻す"}
    </button>
  );
});

export default F_Users_SwitchActiveButton;
