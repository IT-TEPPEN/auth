import {
  P_SystemUser_List,
  P_SystemUser_Detail,
  P_SystemUser_SwitchAction,
  P_SystemUser_CreateForm,
  P_SystemUser_GenerateAccessKeyForm,
} from "@/presentation/system-user/component";
import {
  P_SystemUser_LoadSystemUserFromQueryParameter,
  P_SystemUser_LoadSystemUsers,
} from "@/presentation/system-user/load-data";

export function C_DeveloperMenu_SystemUserSetting() {
  return (
    <P_SystemUser_SwitchAction
      contents={{
        create: <P_SystemUser_CreateForm />,
        list: (
          <P_SystemUser_LoadSystemUsers
            render={(props) => (
              <P_SystemUser_List systemUsers={props.systemUsers} />
            )}
          />
        ),
        detail: (
          <P_SystemUser_LoadSystemUserFromQueryParameter
            render={(props) => (
              <P_SystemUser_Detail
                systemUser={props.systemUser}
                mutate={props.mutate}
              />
            )}
          />
        ),
        "generate-access-key": (
          <P_SystemUser_LoadSystemUserFromQueryParameter
            render={(props) => (
              <P_SystemUser_GenerateAccessKeyForm
                systemUser={props.systemUser}
              />
            )}
          />
        ),
      }}
      defaultAction="list"
    />
  );
}
