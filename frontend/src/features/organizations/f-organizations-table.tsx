import { Table } from "@teppen/react-ui";
import { AiFillDelete } from "react-icons/ai";
import { useLogicDeleteOrganization } from "./logics";
import { usePageStateUsecase } from "@/di/usecase-context";
import { useCacheOrganizations } from "@/presentation/organization/cache";
import { UI_Button_Base } from "@/ui/button";
import { describeApiError } from "@/features/common/api-error";

export default function F_Organizations_Table(props: { toolbarEnd?: React.ReactNode }) {
  const { deleteOrganization } = useLogicDeleteOrganization();
  const cache = useCacheOrganizations();
  const pageStateUsecase = usePageStateUsecase();

  if (cache.isLoading || cache.isError) return <></>;

  return (
    <Table
      toolbarEnd={props.toolbarEnd}
      pagination="auto"
      maxWidth="90vw"
      maxHeight="50vh"
      id="organizations-table"
      rows={cache.data.map((org) => ({
        id: org.id,
        name: org.name,
        parent_name: org.parent
          ? cache.data.find(({ id }) => id === org.parent)?.name ??
            "親組織が見つかりません"
          : "",
        deleteId: org.id,
      }))}
      cols={[
        {
          key: "id",
          label: "ID",
          type: "number",
          minWidth: 100,
          initialWidth: 100,
        },
        {
          key: "name",
          label: "組織名",
          type: "string",
          minWidth: 300,
          initialWidth: 300,
        },
        {
          key: "parent_name",
          label: "親組織",
          type: "string",
          minWidth: 300,
          initialWidth: 300,
        },
        {
          key: "deleteId",
          type: "number",
          render: (_id, row) => (
            <UI_Button_Base
              onClick={(e) => {
                e.preventDefault();

                if (confirm(`組織「${row.name}」を削除しますか？`)) {
                  deleteOrganization(row.deleteId).catch((err) => {
                    alert(describeApiError(err).message);
                  });
                }
              }}
            >
              <AiFillDelete size={24} />
            </UI_Button_Base>
          ),
          disableSort: true,
          disableFilter: true,
        },
      ]}
      onClickRow={(row) => {
        pageStateUsecase.setOrganizationId(row.id.toString());
      }}
      deprecatedOptions={{
        enableDeprecatedCopy: true,
      }}
    />
  );
}
