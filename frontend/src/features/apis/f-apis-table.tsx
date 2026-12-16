import { useState } from "react";
import { Table } from "@teppen/react-ui";
import { describeApiError } from "@/features/common/api-error";
import F_Apis_RegisterForm from "./f-api-register-form";
import { useSWRApis } from "./requests";

function RegisterDialog(props: { onClose: () => void; children: React.ReactNode }) {
  return (
    <div className="fixed inset-0 z-500 grid place-items-center bg-black/20" onKeyDown={(e) => e.key === "Escape" && props.onClose()}>
      <div role="dialog" aria-modal="true" aria-labelledby="api-register-title" className="max-h-[90vh] w-[90%] overflow-y-auto rounded-lg bg-white p-8 md:w-[720px]">
        <div className="flex items-center justify-between">
          <h2 id="api-register-title" className="text-xl font-bold text-slate-900">
            API を登録
          </h2>
          <button type="button" className="text-sm text-slate-600 hover:text-slate-900" onClick={props.onClose}>
            閉じる
          </button>
        </div>
        <div className="mt-6">{props.children}</div>
      </div>
    </div>
  );
}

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
        <RegisterDialog onClose={() => setRegistering(false)}>
          <F_Apis_RegisterForm
            onRegistered={(api) => {
              setRegistering(false);
              mutate([...data, api], { revalidate: true });
            }}
          />
        </RegisterDialog>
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
