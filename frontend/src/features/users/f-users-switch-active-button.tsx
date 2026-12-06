import { memo, useState } from "react";
import { useLogicSwitchActive } from "./logics";
import { describeApiError } from "@/features/common/api-error";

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
