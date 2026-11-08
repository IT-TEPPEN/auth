import { F_Organizations_DeleteMemberIcon } from "./f-organizations-delete-member-icon";
import { useSWROrganizationMembers } from "./requests";
import { Table } from "@teppen/react-ui";

type TProps = {
  organizationId: number;
};

export default function F_Organizations_MembersTable({
  organizationId,
}: TProps) {
  const { data: members } = useSWROrganizationMembers(organizationId);

  if (!members) return <></>;

  return (
    <Table
      maxWidth="90vw"
      maxHeight="50vh"
      id="organizations-members-table"
      rows={members.map((user) => ({
        id: user.id,
        employee_num: user.employee_num ?? "",
        organization_name: user.organization_name ?? "",
        name: user.name ?? "",
        email: user.email,
        deleteId: user.id,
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
          key: "organization_name",
          label: "所属組織",
          type: "string",
          minWidth: 300,
          initialWidth: 300,
        },
        {
          key: "name",
          label: "名前",
          type: "string",
          minWidth: 300,
          initialWidth: 300,
        },
        {
          key: "email",
          label: "メールアドレス",
          type: "string",
          minWidth: 300,
          initialWidth: 300,
        },
        {
          key: "deleteId",
          type: "number",
          render: (_id, row) => (
            <F_Organizations_DeleteMemberIcon
              organizationId={organizationId}
              userId={row.id}
            />
          ),
          disableSort: true,
          disableFilter: true,
        },
      ]}
      deprecatedOptions={{
        enableDeprecatedCopy: true,
      }}
    />
  );
}
