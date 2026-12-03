import { ButtonOnClickEvent } from "@/features/common/types/event-types";
import { useLogicDeleteMember } from "../logics";
import { describeApiError } from "@/features/common/api-error";

export function useHookDeleteMember(organizationId: number, memberId: number) {
  const { deleteMember } = useLogicDeleteMember(organizationId, memberId);

  const onClickDeleteMember: ButtonOnClickEvent = (e) => {
    e.preventDefault();
    deleteMember().catch((err) => {
      alert(`メンバー削除に失敗しました。\n${describeApiError(err).message}`);
    });
  };

  return { onClickDeleteMember };
}
