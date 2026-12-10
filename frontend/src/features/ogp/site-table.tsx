import { useLogicDeleteSite, useSWRSites } from "./logics";
import { UI_Button_Base } from "@/ui/button";
import { Table } from "@teppen/react-ui";
import { AiFillDelete } from "react-icons/ai";
import { describeApiError } from "@/features/common/api-error";

export function F_Ogp_SiteTable(props: { toolbarEnd?: React.ReactNode }) {
  const { data, isLoading, error, mutate } = useSWRSites();
  const { deleteSite } = useLogicDeleteSite();

  if (isLoading) return <></>;
  if (error) return <></>;
  if (!data) return <></>;

  return (
    <Table
      toolbarEnd={props.toolbarEnd}
      pagination="auto"
      maxWidth="90vw"
      maxHeight="50vh"
      rows={data.map((site) => ({
        ...site,
        deleteId: site.id,
      }))}
      cols={[
        {
          key: "id",
          label: "ID",
          type: "number",
          minWidth: 100,
          initialWidth: 200,
        },
        {
          key: "url",
          label: "連携サイトURL",
          type: "string",
          minWidth: 300,
          initialWidth: 800,
        },
        {
          key: "deleteId",
          type: "number",
          render: (_id, row) => (
            <UI_Button_Base
              onClick={(e) => {
                e.preventDefault();

                let message = "以下のサイトを削除します。よろしいですか。\n\n";
                message += `URL: ${row.url}\n`;

                if (confirm(message)) {
                  deleteSite(row.deleteId)
                    .then(() => {
                      mutate();
                    })
                    .catch((err) => {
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
      deprecatedOptions={{
        enableDeprecatedCopy: true,
      }}
    />
  );
}
