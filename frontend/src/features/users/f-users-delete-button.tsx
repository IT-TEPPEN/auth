import { memo, useState } from "react";
import { useLogicDeleteUser } from "./logics";
import { unmanagedLines, unmanagedOf } from "./requests";
import { describeApiError } from "@/features/common/api-error";

type TProps = {
  userId: number;
  name: string;
};

// Deleting cannot be undone (ADR-013): the record stays, and the email and the employee number become
// free for a new account.
const F_Users_DeleteButton = memo(function DeleteButton({ userId, name }: TProps) {
  const { deleteUser } = useLogicDeleteUser();
  const [sending, setSending] = useState(false);

  const onClick = () => {
    if (
      !confirm(
        `${name}さんを削除しますか。元に戻せません。\n` +
          "サインインできなくなり、ほかのアプリでも新しいトークンを受け取れなくなります。発行済みのトークンは期限まで使えます。\n" +
          "記録（ID・メールアドレス・社員番号）は残り、同じメールアドレスと社員番号で作り直せます（新しい ID になります）。"
      )
    )
      return;

    setSending(true);
    deleteUser(userId)
      .catch((err) => {
        const unmanaged = unmanagedOf(err);
        if (!unmanaged) throw err;
        if (
          !confirm(
            `${name}さんのほかに、有効な管理者や持ち主がいないものがあります。\n${unmanagedLines(unmanaged)}\n\n` +
              (unmanaged.systemUsers.length > 0 ? "これらのシステムユーザーも削除します。元に戻せません。\n" : "") +
              (unmanaged.groups.length > 0
                ? `${name}さんはグループから外れ、これらのグループには管理者がいなくなります。管理者権限を持つユーザーが、あとから管理者を入れられます。\n`
                : "") +
              (unmanaged.apps.length > 0
                ? "これらのアプリは動いたまま、持ち主がいなくなります。管理者権限を持つユーザーが、あとから持ち主を入れられます。\n"
                : "") +
              `\n${name}さんを削除しますか。そうしたくない場合は、キャンセルして、先にほかの人を管理者や持ち主に追加してください。`
          )
        )
          return;
        return deleteUser(userId, true);
      })
      .catch((err) => {
        alert(`削除に失敗しました。\n${describeApiError(err).message}`);
      })
      .finally(() => setSending(false));
  };

  return (
    <button
      type="button"
      className="rounded border border-red-300 px-2 py-0.5 text-sm text-red-700 disabled:opacity-50"
      disabled={sending}
      onClick={onClick}
    >
      削除
    </button>
  );
});

export default F_Users_DeleteButton;
