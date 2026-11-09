import { memo } from "react";
import { useHookSwitchAdminCheck } from "./hooks/switch-admin-checkbox-hook";

type TProps = {
  userId: number;
  currentIsAdmin: boolean;
};

const F_Users_SwitchAdminCheck = memo(function SwitchAdminCheckBox({
  userId,
  currentIsAdmin,
}: TProps) {
  const { onChangeIsAdmin } = useHookSwitchAdminCheck(userId, !currentIsAdmin);

  return (
    <input
      type="checkbox"
      checked={currentIsAdmin}
      onChange={onChangeIsAdmin}
    />
  );
});

export default F_Users_SwitchAdminCheck;
