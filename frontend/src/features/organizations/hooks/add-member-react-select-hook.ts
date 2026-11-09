import { ReactSelectOnChange } from "@/features/common/types/event-types";
import { useLogicAddMember } from "../logics";

export function useHookAddMember(organizationId: number) {
  const { addMember } = useLogicAddMember(organizationId);

  const onChangeAddMember: ReactSelectOnChange = (e) => {
    e &&
      addMember(parseInt(e.value)).catch(() => {
        alert("メンバー追加に失敗しました。");
      });
  };

  return { onChangeAddMember };
}
