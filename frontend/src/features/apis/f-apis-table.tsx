import { useState } from "react";
import { Table } from "@teppen/react-ui";
import { describeApiError } from "@/features/common/api-error";
import { UI_Dialog_Form } from "@/ui/dialog";
import F_Apis_RegisterForm from "./f-api-register-form";
import { useSWRApis } from "./requests";

export default function F_Apis_Table() {
  const { data, error, mutate } = useSWRApis();
  const [registering, setRegistering] = useState(false);

  if (error) {
    return (
      <p role="alert" className="text-red-600">
        {describeApiError(error).message}
      </p>
    );
  }
  if (!data) return <></>;

  return (
    <>
      {registering && (
        <UI_Dialog_Form title="API を登録" onClose={() => setRegistering(false)}>
          <F_Apis_RegisterForm
            onRegistered={(api) => {
              setRegistering(false);
              mutate([...data, api], { revalidate: true });
            }}
          />
        </UI_Dialog_Form>
      )}
      <Table
        toolbarEnd={
          <button
            type="button"
            className="whitespace-nowrap rounded-md bg-sky-600 px-4 py-2 text-sm font-medium text-white hover:bg-sky-700"
            onClick={() => setRegistering(true)}
          >
            API を登録
          </button>
        }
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
    </>
  );
}
