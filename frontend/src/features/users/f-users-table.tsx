import { useSWRUsers, useMutateUsers } from "@/features/users/requests";
import F_Users_SwitchAdminCheck from "./f-users-switch-admin-checkbox";
import F_Users_SwitchActiveButton from "./f-users-switch-active-button";
import F_Users_DeleteButton from "./f-users-delete-button";
import { TResponseUserInfo, TUserStatus } from "./types/response-types";
import { reqDeleteMember, reqPostMember, useSWROrganizations } from "../organizations/requests";
import { Table } from "@teppen/react-ui";

type TProps = {
  status?: TUserStatus;
};

const emptyMessages: Record<TUserStatus, string> = {
  active: "ユーザーがいません。",
  deactivated: "無効なユーザーはいません。",
  deleted: "削除したユーザーはいません。",
};

type TOrganization = { id: number; name: string };

function changeOrganization(user: TResponseUserInfo, next: string, orgs: TOrganization[]): Promise<void> | undefined {
  const name = user.name ?? user.email;
  if (next === "") {
    if (!confirm(`${name}さんを無所属にしますか。`)) return;
    return reqDeleteMember(user.organization_id!, user.id).then(() => {});
  }
  const org = orgs.find((o) => o.id === Number(next));
  if (!org || !confirm(`${name}さんを${org.name}に所属させますか。`)) return;
  const leave = user.organization_id ? reqDeleteMember(user.organization_id, user.id) : Promise.resolve();
  return leave.then(() => reqPostMember(org.id, { user_id: user.id })).then(() => {});
}

export default function F_Users_Table({ status = "active" }: TProps) {
  const { data, isLoading, error } = useSWRUsers(status);
  const { data: orgs } = useSWROrganizations();
  const { mutateUsers } = useMutateUsers();

  if (error) return <p className="text-sm text-red-700">ユーザーを読み込めませんでした。</p>;
  // Deleted users are a record only: nothing about them can change.
  const deleted = status === "deleted";
  const users = data ?? [];
  const byId = new Map(users.map((u) => [u.id, u]));
  const orgName = (id: number | null) => orgs?.find((o) => o.id === id)?.name ?? "";

  return (
    <Table
      loading={isLoading}
      noDataMessage={emptyMessages[status]}
      rows={users.map((row) => ({
        id: row.id,
        name: row.name ?? "",
        email: row.email,
        employee_num: row.employee_num ?? "",
        organizationId: row.organization_id?.toString() ?? "",
        phs_number: row.phs_number ?? "",
        isAdmin: row.is_admin ? 1 : 0,
        actions: "",
      }))}
      initialCondition={{ pagination: { rowCountPerPage: 50 } }}
      cols={[
        {
          key: "name",
          label: "氏名",
          type: "string",
          pinned: true,
          initialWidth: 280,
          filterValue: (row) => `${row.name} ${row.email}`,
          sortValue: (row) => row.name,
          render: (name, row) => (
            <div className="leading-tight">
              <div className="font-medium text-slate-900">{name}</div>
              <div className="text-xs text-slate-500">{row.email}</div>
            </div>
          ),
        },
        { key: "employee_num", label: "社員番号", type: "string", initialWidth: 120 },
        {
          key: "organizationId",
          label: "所属",
          type: "string",
          initialWidth: 200,
          sortValue: (row) => orgName(Number(row.organizationId) || null),
          filterValue: (row) => orgName(Number(row.organizationId) || null),
          render: (organizationId, row) =>
            deleted ? (
              <span>{orgName(Number(organizationId) || null) || "-"}</span>
            ) : (
              <select
                aria-label={`${row.name}さんの所属`}
                className="w-full rounded border border-slate-300 bg-white px-2 py-1 text-sm"
                value={organizationId}
                // The table takes a mousedown in a cell as a cell selection and moves the focus to its
                // own input, which closes the dropdown before an organization can be picked.
                onMouseDown={(e) => e.stopPropagation()}
                onChange={(e) => {
                  changeOrganization(byId.get(row.id)!, e.target.value, orgs ?? [])
                    ?.catch((err: Error) => alert(`所属を変えられませんでした。\n${err.message}`))
                    .finally(mutateUsers);
                }}
              >
                <option value="">（無所属）</option>
                {(orgs ?? []).map((org) => (
                  <option key={org.id} value={org.id.toString()}>
                    {org.name}
                  </option>
                ))}
              </select>
            ),
        },
        { key: "phs_number", label: "PHS番号", type: "string", initialWidth: 110 },
        {
          key: "isAdmin",
          label: "管理者",
          type: "number",
          initialWidth: 90,
          render: (isAdmin, row) =>
            deleted ? (
              <span>{isAdmin === 1 ? "はい" : "-"}</span>
            ) : (
              <F_Users_SwitchAdminCheck userId={row.id} currentIsAdmin={isAdmin === 1} />
            ),
        },
        {
          key: "actions",
          label: deleted ? "状態" : "操作",
          type: "string",
          initialWidth: 220,
          disableSort: true,
          render: (_, row) =>
            deleted ? (
              <span className="rounded bg-red-100 px-2 py-0.5 text-xs text-red-800">削除済み</span>
            ) : (
              <div className="flex gap-2">
                <F_Users_SwitchActiveButton
                  userId={row.id}
                  name={row.name}
                  currentIsActive={status === "active"}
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
