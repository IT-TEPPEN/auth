import { ButtonOnClickEvent } from "@/features/common/types/event-types";
import { useLogicDeleteMember } from "../logics";

export function useHookDeleteMember(organizationId: number, memberId: number) {
  const { deleteMember } = useLogicDeleteMember(organizationId, memberId);

  const onClickDeleteMember: ButtonOnClickEvent = (e) => {
    e.preventDefault();
    deleteMember().catch(() => {
      alert("メンバー削除に失敗しました。");
    });
  };

  return { onClickDeleteMember };
}
