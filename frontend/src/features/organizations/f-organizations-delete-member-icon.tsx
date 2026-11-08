import { ImUserMinus } from "react-icons/im";
import { useHookDeleteMember } from "./hooks/delete-member-button-hook";

type TPropsDeleteMemberIcon = {
  organizationId: number;
  userId: number;
};

export function F_Organizations_DeleteMemberIcon(
  props: TPropsDeleteMemberIcon
) {
  const { onClickDeleteMember } = useHookDeleteMember(
    props.organizationId,
    props.userId
  );

  return (
    <button onClick={onClickDeleteMember}>
      <ImUserMinus />
    </button>
  );
}
