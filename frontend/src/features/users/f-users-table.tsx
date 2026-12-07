import { useSWRUsers } from "@/features/users/requests";
import F_Users_SwitchAdminCheck from "./f-users-switch-admin-checkbox";
import F_Users_SwitchActiveButton from "./f-users-switch-active-button";
import F_Users_DeleteButton from "./f-users-delete-button";
import { TUserStatus } from "./types/response-types";
import {
  reqDeleteMember,
  reqPostMember,
  useSWROrganizations,
} from "../organizations/requests";
import { Table } from "@teppen/react-ui";

type TProps = {
  status?: TUserStatus;
};

const emptyMessages: Record<TUserStatus, string> = {
  active: "ユーザーがいません。",
  deactivated: "無効なユーザーはいません。",
  deleted: "削除したユーザーはいません。",
};

export default function F_Users_Table({ status = "active" }: TProps) {
  const { data, isLoading, error, mutate } = useSWRUsers(status);
  const { data: resOrg } = useSWROrganizations();

  if (isLoading) return <div>loading...</div>;
  if (error) return <div>error</div>;
  if (!data) return <></>;
  if (data.length === 0) return <div>{emptyMessages[status]}</div>;
  // Deleted users are a record only: nothing about them can change.
  const deleted = status === "deleted";

  return (
    <Table
      maxWidth="90vw"
      maxHeight="50vh"
      rows={data.map((row) => ({
        id: row.id,
        employee_num: row.employee_num ?? "",
        name: row.name ?? "",
        organizationId: row.organization_id?.toString() ?? "",
        email: row.email,
        phs_number: row.phs_number ?? "",
        isAdmin: row.is_admin ? 1 : 0,
        isActive: row.status === "deactivated" ? 0 : 1,
      }))}
      cols={[
        {
          key: "employee_num",
          label: "社員番号",
          type: "string",
          minWidth: 200,
          initialWidth: 200,
        },
        {
          key: "name",
          label: "氏名",
          type: "string",
          minWidth: 200,
          initialWidth: 200,
        },
        {
          key: "organizationId",
          label: "所属",
          type: "select",
          minWidth: 200,
          initialWidth: 200,
          options: resOrg
            ? resOrg.map((org) => ({
                value: org.id.toString(),
                label: org.name,
              }))
            : [],
          editable: !deleted,
          allowEmpty: true,
          onCellBlur: (_key, organizationId, current, complete) => {
            if (organizationId === "") {
              const flag = confirm(
                `${current.name}さんを無所属にしますが、よろしいでしょうか。`
              );

              if (!flag) {
                complete();
                return;
              }

              if (!current.organizationId) {
                alert("既に無所属です。");
                return;
              }

              reqDeleteMember(parseInt(current.organizationId), current.id)
                .then(() => {
                  mutate();
                })
                .finally(() => {
                  complete();
                });
            } else {
              const org_name = resOrg!.find(
                (org) => org.id === parseInt(organizationId)
              )?.name;

              if (!org_name) {
                alert("組織が見つかりませんでした。");
                return;
              }

              const flag = confirm(
                `${current.name}さんを${org_name}に所属させますか。`
              );

              if (!flag) {
                complete();
                return;
              }

              if (current.organizationId) {
                reqDeleteMember(parseInt(current.organizationId), current.id)
                  .then(() =>
                    reqPostMember(parseInt(organizationId), {
                      user_id: current.id,
                    })
                  )
                  .then(() => {
                    mutate();
                  })
                  .finally(() => {
                    complete();
                  });
              } else {
                reqPostMember(parseInt(organizationId), {
                  user_id: current.id,
                })
                  .then(() => {
                    mutate();
                  })
                  .finally(() => {
                    complete();
                  });
              }
            }
          },
        },
        {
          key: "email",
          label: "メールアドレス",
          type: "string",
          minWidth: 300,
          initialWidth: 300,
        },
        { key: "phs_number", label: "PHS番号", type: "string" },
        {
          key: "isAdmin",
          label: "管理者",
          type: "number",
          render: (isAdmin, row) =>
            deleted ? (
              <span>{isAdmin === 1 ? "はい" : "-"}</span>
            ) : (
              <F_Users_SwitchAdminCheck
                userId={row.id}
                currentIsAdmin={isAdmin === 1}
              />
            ),
        },
        {
          key: "isActive",
          label: "状態",
          type: "number",
          minWidth: 200,
          initialWidth: 200,
          render: (isActive, row) =>
            deleted ? (
              <span>削除済み</span>
            ) : (
              <div className="flex gap-2">
                <F_Users_SwitchActiveButton
                  userId={row.id}
                  name={row.name}
                  currentIsActive={isActive === 1}
                />
                <F_Users_DeleteButton userId={row.id} name={row.name} />
              </div>
            ),
        },
      ]}
      deprecatedOptions={{
        enableDeprecatedCopy: true,
      }}
    />
  );
}
