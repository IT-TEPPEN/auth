import { Table } from "@teppen/react-ui";
import { describeApiError } from "@/features/common/api-error";
import { useSWRApis } from "./requests";

export default function F_Apis_Table() {
  const { data, error } = useSWRApis();

  if (error) {
    return (
      <p role="alert" className="text-red-600">
        {describeApiError(error).message}
      </p>
    );
  }
  if (!data) return <></>;

  return (
    <Table
      pagination="auto"
      maxWidth="90vw"
      rows={data.map((api) => ({
        id: api.id,
        name: api.built_in ? `${api.name}（認証アプリ自身）` : api.name,
        identifier: api.identifier,
        description: api.description,
        scopes: api.scopes.map((s) => s.name).join(" "),
      }))}
      cols={[
        { key: "name", label: "名前", type: "string", initialWidth: 220 },
        {
          key: "identifier",
          label: "識別子（aud）",
          type: "string",
          initialWidth: 320,
          render: (v) => <span className="font-mono">{v}</span>,
        },
        { key: "scopes", label: "スコープ", type: "string", initialWidth: 320, render: (v) => <span className="font-mono">{v}</span> },
        { key: "description", label: "説明", type: "string", initialWidth: 300 },
      ]}
    />
  );
}
