import { useSWRMyTokens } from "./requests";
import { Table } from "@teppen/react-ui";
import { AiFillDelete } from "react-icons/ai";
import { useLogicDeleteMyToken } from "./logics";
import { UI_Button_Base } from "@/ui/button";
import { describeApiError } from "@/features/common/api-error";

export default function F_Tokens_ValidRefreshTokenTable() {
  const { data, mutate } = useSWRMyTokens();
  const { deleteMyToken } = useLogicDeleteMyToken();

  if (!data) return <></>;

  return (
    <Table
      maxWidth="90vw"
      maxHeight="50vh"
      rows={data.map((row) => ({
        id: row.id,
        usecase: row.usecase,
        token_exp: new Date(row.token_exp).toLocaleString(),
        key: row.key,
        deleteId: row.id,
      }))}
      cols={[
        {
          key: "usecase",
          label: "サイト",
          type: "string",
          minWidth: 300,
          initialWidth: 300,
        },
        {
          key: "token_exp",
          label: "リフレッシュ期限",
          type: "string",
          minWidth: 300,
          initialWidth: 500,
        },
        {
          key: "key",
          label: "識別子",
          type: "string",
          minWidth: 300,
          initialWidth: 500,
        },
        {
          key: "deleteId",
          type: "number",
          render: (_id, row) => (
            <UI_Button_Base
              onClick={(e) => {
                e.preventDefault();

                let message = `${row.usecase}から強制サインアウトさせます。よろしいですか。\n\n`;
                message += `識別子: ${row.key}\n`;
                message += `リフレッシュ期限: ${row.token_exp}\n`;

                if (confirm(message)) {
                  deleteMyToken(row.key)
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
