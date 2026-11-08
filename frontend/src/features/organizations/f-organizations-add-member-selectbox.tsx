"use strict";

import Select from "react-select";
import { useSWRUsersNotBelongOrganization } from "@/features/users/requests";
import { useHookAddMember } from "./hooks/add-member-react-select-hook";
import { UI_Text_P } from "@/ui/text";

type TPropsAddMemberSelect = {
  organizationId: number;
};

export function F_Organizations_AddMemberSelectBox(
  props: TPropsAddMemberSelect
) {
  const { data: userlist } = useSWRUsersNotBelongOrganization();
  const { onChangeAddMember } = useHookAddMember(props.organizationId);

  return (
    <>
      <div className="my-2">
        <UI_Text_P>メンバー追加</UI_Text_P>
      </div>
      <Select
        options={
          userlist
            ? userlist.map((user) => ({
                value: user.id.toString(),
                label: `${user.employee_num} | ${user.name} <${user.email}>`,
              }))
            : []
        }
        placeholder="ユーザーを選択して、組織に追加"
        onChange={onChangeAddMember}
        value={null}
        noOptionsMessage={() => "ユーザーが見つかりません"}
      />
    </>
  );
}
