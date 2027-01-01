import { useState } from "react";
import { useSWRConfig } from "swr";
import { useSWRApis } from "@/features/apis/requests";
import { useSWRApp } from "@/features/apps/requests";
import { TApp } from "@/features/apps/types";
import { describeApiError } from "@/features/common/api-error";
import { useSWRApiGrants, useSWRAppGrants } from "@/features/grants/requests";
import { useSWRSSO } from "@/features/sso/requests";
import { UI_Dialog } from "@/ui/dialog";
import { withdrawAppApproval } from "./requests";
import { withdrawalOf } from "./withdrawal";

// For administrators: withdraws the approval, once it told what stops with it.
export default function F_AppApprovals_WithdrawButton(props: { app: TApp }) {
  const [open, setOpen] = useState(false);
  return (
    <>
      <button
        type="button"
        className="rounded-md border border-red-300 bg-white px-3 py-1.5 text-sm text-red-700 hover:bg-red-50"
        onClick={() => setOpen(true)}
      >
        承認を外す
      </button>
      <UI_Dialog title={`「${props.app.name}」の承認を外しますか`} open={open} onClose={() => setOpen(false)}>
        <Confirm app={props.app} onClose={() => setOpen(false)} />
      </UI_Dialog>
    </>
  );
}

function Confirm(props: { app: TApp; onClose: () => void }) {
  const { app } = props;
  const { mutate } = useSWRConfig();
  const refreshApp = useSWRApp(app.id).mutate;
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");

  const run = async () => {
    setMessage("");
    setBusy(true);
    try {
      await withdrawAppApproval(app.id);
      props.onClose();
      await refreshApp();
      // The grants approved because the app is approved stop with the approval.
      await mutate(`/api/v3/apps/${encodeURIComponent(app.id)}/grants`);
      await mutate("/api/v3/apps");
    } catch (err) {
      setMessage(describeApiError(err).message);
      setBusy(false);
    }
  };

  return (
    <div className="flex flex-col gap-4 text-sm text-slate-700">
      <Effects app={app} />
      <ul className="list-disc space-y-1 pl-5">
        <li>鍵も消えます。戻すには、持ち主がもう一度申し込み、承認を受けます。</li>
        <li>ほかのアプリの API では、渡し済みのトークンを最長 1 時間使えることがあります。</li>
      </ul>
      {message && (
        <p role="alert" className="text-red-600">
          {message}
        </p>
      )}
      <div className="flex justify-end gap-3">
        <button type="button" className="rounded-md border border-slate-300 bg-white px-4 py-2 hover:bg-slate-100" onClick={props.onClose}>
          やめる
        </button>
        <button
          type="button"
          className="rounded-md bg-red-600 px-4 py-2 font-medium text-white hover:bg-red-700 disabled:opacity-50"
          disabled={busy}
          onClick={run}
        >
          承認を外す
        </button>
      </div>
    </div>
  );
}

// An approval is withdrawn in a hurry too, so a failure to tell the effects does not stop it.
function Effects(props: { app: TApp }) {
  const { app } = props;
  const apis = useSWRApis();
  const uses = useSWRAppGrants(app.id);
  const ownApi = apis.data?.find((a) => a.app_id === app.id);
  const usedBy = useSWRApiGrants(ownApi?.id ?? null);
  const sso = useSWRSSO(app.id);

  if (apis.error || uses.error || usedBy.error || sso.error) {
    return (
      <p role="alert" className="text-amber-800">
        何が使えなくなるかを調べられませんでした。
      </p>
    );
  }
  if (!apis.data || !uses.data || sso.data === undefined || (ownApi && !usedBy.data)) {
    return <p className="text-slate-500">何が使えなくなるかを調べています…</p>;
  }
  const { ends, goesOn } = withdrawalOf({
    app,
    apis: apis.data,
    uses: uses.data,
    usedBy: usedBy.data ?? [],
    signsPeopleIn: sso.data !== null && sso.data !== "off",
  });
  return (
    <>
      <section aria-label="使えなくなること" className="rounded-md bg-red-50 p-3">
        <h3 className="font-bold text-red-800">使えなくなること</h3>
        {ends.length === 0 ? <p className="mt-1">今の許可では、ありません。</p> : <Items items={ends} />}
      </section>
      {goesOn.length > 0 && (
        <section aria-label="今までどおり使えること" className="rounded-md bg-emerald-50 p-3">
          <h3 className="font-bold text-emerald-800">今までどおり使えること</h3>
          <Items items={goesOn} />
        </section>
      )}
    </>
  );
}

function Items(props: { items: string[] }) {
  return (
    <ul className="mt-1 list-disc space-y-1 pl-5">
      {props.items.map((i) => (
        <li key={i}>{i}</li>
      ))}
    </ul>
  );
}
