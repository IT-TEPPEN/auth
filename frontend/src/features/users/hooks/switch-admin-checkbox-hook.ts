import { useCallback } from "react";
import { useLogicSwitchAdmin } from "../logics";

export function useHookSwitchAdminCheck(
  userId: number,
  settingIsAdmin: boolean
) {
  const { switchAdmin } = useLogicSwitchAdmin();

  const onChangeIsAdmin: React.ChangeEventHandler<HTMLInputElement> =
    useCallback(
      (e) => {
        e.preventDefault();
        switchAdmin(userId, settingIsAdmin).catch((_err) => {
          alert("管理者変更に失敗しました。");
        });
      },
      // eslint-disable-next-line react-hooks/exhaustive-deps
      [userId, settingIsAdmin]
    );

  return { onChangeIsAdmin };
}
