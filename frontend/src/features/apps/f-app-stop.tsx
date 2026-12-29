import { useState } from "react";
import { displayTime } from "@/features/app-approvals/display-time";
import { describeApiError } from "@/features/common/api-error";
import { useAccountLabel } from "@/features/users/account-label";
import { UI_Dialog } from "@/ui/dialog";
import { TAppAbilities } from "./abilities";
import { resumeApp, stopApp, useRefreshApps, useSWRApp } from "./requests";
import { TApp } from "./types";

// Tells that an administrator stopped the app (ADR-026 §4), and lets an administrator resume it.
export function F_Apps_StoppedNotice(props: { app: TApp; abilities: TAppAbilities }) {
  const { app, abilities } = props;
  const accountLabel = useAccountLabel(app.stopped ? [app.stopped.stopped_by] : []);
  const [open, setOpen] = useState(false);
  if (!app.stopped) return null;
  return (
    <section
      aria-label="停止中"
      className="flex flex-wrap items-center justify-between gap-4 rounded-lg border border-red-200 bg-red-50 p-4"
    >
      <div className="text-sm text-red-900">
        <p className="font-bold">このアプリは止められています</p>
        <p className="mt-1">
          サインインもトークンの取得もできません。
          {!abilities.admin && "再開するには、管理者に連絡してください。"}
        </p>
        <p className="mt-1 text-xs text-red-800">
          止めた人：{accountLabel(app.stopped.stopped_by)}（{displayTime(app.stopped.stopped_at)}）
        </p>
      </div>
      {abilities.admin && (
        <button
          type="button"
          className="rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm hover:bg-slate-100"
          onClick={() => setOpen(true)}
        >
          再開する
        </button>
      )}
      <ConfirmDialog
        app={app}
        open={open}
        onClose={() => setOpen(false)}
        title={`「${app.name}」を再開しますか`}
        effects={["サインインと、トークンの取得ができるようになります。", "止める前のトークンは使えません。使う人は、サインインし直します。"]}
        action={{ label: "再開する", run: resumeApp, className: "bg-sky-600 hover:bg-sky-700" }}
      />
    </section>
  );
}

// For administrators: stops an app in an emergency, whether approved or not.
export function F_Apps_StopButton(props: { app: TApp }) {
  const { app } = props;
  const [open, setOpen] = useState(false);
  return (
    <>
      <button
        type="button"
        className="rounded-md border border-red-300 bg-white px-3 py-1.5 text-sm text-red-700 hover:bg-red-50"
        onClick={() => setOpen(true)}
      >
        アプリを止める
      </button>
      <ConfirmDialog
        app={app}
        open={open}
        onClose={() => setOpen(false)}
        title={`「${app.name}」を止めますか`}
        effects={[
          "だれもこのアプリにサインインできず、システムユーザーもトークンを取れなくなります。",
          "渡し済みのトークンも、認証アプリはすぐに断ります。ほかのアプリの API では、最長 1 時間使えることがあります。",
          "アプリの中に残っているサインイン状態と、旧形式のトークンは止まりません。",
          "承認や設定は残り、いつでも再開できます。",
        ]}
        action={{ label: "アプリを止める", run: stopApp, className: "bg-red-600 hover:bg-red-700" }}
      />
    </>
  );
}

function ConfirmDialog(props: {
  app: TApp;
  open: boolean;
  onClose: () => void;
  title: string;
  effects: string[];
  action: { label: string; run: (id: string) => Promise<unknown>; className: string };
}) {
  const { app, action } = props;
  const refreshApp = useSWRApp(app.id).mutate;
  const refreshApps = useRefreshApps();
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");

  const run = async () => {
    setMessage("");
    setBusy(true);
    try {
      await action.run(app.id);
      props.onClose();
      await Promise.all([refreshApp(), refreshApps()]);
    } catch (err) {
      setMessage(describeApiError(err).message);
    } finally {
      setBusy(false);
    }
  };

  return (
    <UI_Dialog title={props.title} open={props.open} onClose={props.onClose}>
      <div className="flex flex-col gap-4">
        <ul className="list-disc space-y-1 pl-5 text-sm text-slate-700">
          {props.effects.map((e) => (
            <li key={e}>{e}</li>
          ))}
        </ul>
        {message && (
          <p role="alert" className="text-sm text-red-600">
            {message}
          </p>
        )}
        <div className="flex justify-end gap-3">
          <button type="button" className="rounded-md border border-slate-300 bg-white px-4 py-2 text-sm hover:bg-slate-100" onClick={props.onClose}>
            やめる
          </button>
          <button
            type="button"
            className={`rounded-md px-4 py-2 text-sm font-medium text-white disabled:opacity-50 ${action.className}`}
            disabled={busy}
            onClick={run}
          >
            {action.label}
          </button>
        </div>
      </div>
    </UI_Dialog>
  );
}
