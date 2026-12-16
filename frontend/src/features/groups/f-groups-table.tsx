import { useState } from "react";
import { Link, useNavigate } from "react-router";
import { Table } from "@teppen/react-ui";
import { useAccountLabel } from "@/features/users/account-label";
import { UI_Dialog_Form } from "@/ui/dialog";
import F_Groups_CreateForm from "./f-group-create-form";
import F_Groups_Error from "./f-groups-error";
import { useSWRGroups } from "./requests";

export default function F_Groups_Table() {
  const { data, error } = useSWRGroups();
  const accountLabel = useAccountLabel();
  const navigate = useNavigate();
  const [creating, setCreating] = useState(false);

  if (error) return <F_Groups_Error error={error} />;
  if (!data) return <></>;

  return (
    <>
      {creating && (
        <UI_Dialog_Form title="グループを作る" onClose={() => setCreating(false)}>
          <F_Groups_CreateForm onCreated={(group) => navigate(`/groups/${group.id}`)} />
        </UI_Dialog_Form>
      )}
      <Table
        toolbarEnd={
          <button
            type="button"
            className="whitespace-nowrap rounded-md bg-sky-600 px-4 py-2 text-sm font-medium text-white hover:bg-sky-700"
            onClick={() => setCreating(true)}
          >
            グループを作る
          </button>
        }
        pagination="auto"
        maxWidth="90vw"
        rows={data.map((group) => ({
          id: group.id,
          name: group.name,
          description: group.description,
          managers: group.managers.map(accountLabel).join("、"),
          members: group.members.length,
        }))}
        cols={[
          {
            key: "name",
            label: "名前",
            type: "string",
            initialWidth: 220,
            render: (name, row) => (
              <Link to={`/groups/${row.id}`} className="text-sky-700 hover:underline">
                {name}
              </Link>
            ),
          },
          { key: "description", label: "説明", type: "string", initialWidth: 300 },
          { key: "managers", label: "管理者", type: "string", initialWidth: 300 },
          { key: "members", label: "メンバーの数", type: "number", initialWidth: 120 },
        ]}
      />
    </>
  );
}
