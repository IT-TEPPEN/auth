import { ReactSelectOnChange } from "@/features/common/types/event-types";
import { useLogicAddMember } from "../logics";
import { describeApiError } from "@/features/common/api-error";

export function useHookAddMember(organizationId: number) {
  const { addMember } = useLogicAddMember(organizationId);

  const onChangeAddMember: ReactSelectOnChange = (e) => {
    e &&
      addMember(parseInt(e.value)).catch((err) => {
        alert(`メンバー追加に失敗しました。\n${describeApiError(err).message}`);
      });
  };

  return { onChangeAddMember };
}
