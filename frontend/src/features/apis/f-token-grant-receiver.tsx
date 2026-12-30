import { useState } from "react";
import { displayTime } from "@/features/app-approvals/display-time";
import { describeApiError } from "@/features/common/api-error";
import { useAccountLabel } from "@/features/users/account-label";
import { UI_Dialog } from "@/ui/dialog";
import { approveTokenGrantReceiver, withdrawTokenGrantReceiver } from "./requests";
import { TApi, TTokenGrantReceiver } from "./types";

const button = "rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm hover:bg-slate-100";

// Whether an administrator approved the API as a receiver of token grants (ADR-010 §1.3), with the
// buttons for administrators.
export default function F_Apis_TokenGrantReceiver(props: {
  api: TApi;
  receiver: TTokenGrantReceiver | null;
  admin: boolean;
  onChanged: () => Promise<unknown>;
}) {
  const { api, receiver, admin, onChanged } = props;
  const [open, setOpen] = useState<"approve" | "withdraw" | null>(null);
  const accountLabel = useAccountLabel(receiver ? [receiver.approved_by] : []);
  const close = () => setOpen(null);

  return (
    <section aria-label="一時トークンの受け手" className="flex flex-wrap items-start justify-between gap-4 border-t border-slate-100 pt-4 text-sm">
      <div className="min-w-0">
        <h3 className="font-medium">一時トークンの受け手</h3>
        {receiver ? (
          <>
            <p className="mt-1">
              受け付ける操作の種類：<span className="break-all font-mono">{receiver.authorization_details_types.join("、")}</span>
            </p>
            <p className="mt-1 text-xs text-slate-500">
              承認した人：{accountLabel(receiver.approved_by)}（{displayTime(receiver.approved_at)}）
            </p>
          </>
        ) : (
          <p className="mt-1 text-slate-500">
            承認されていません。
            {!admin && "一時トークンを受け取るには、受け付ける操作の種類を決めて、管理者に承認を頼んでください。"}
          </p>
        )}
      </div>
      {admin && (
        <div className="flex gap-2">
          <button type="button" className={button} onClick={() => setOpen("approve")}>
            {receiver ? "種類を変える" : "受け手として承認する"}
          </button>
          {receiver && (
            <button type="button" className={`${button} text-red-700`} onClick={() => setOpen("withdraw")}>
              承認を外す
            </button>
          )}
        </div>
      )}
      <UI_Dialog title={`「${api.name}」を受け手として承認しますか`} open={open === "approve"} onClose={close}>
        {open === "approve" && (
          <ApproveForm
            initial={receiver?.authorization_details_types ?? []}
            send={(types) => approveTokenGrantReceiver(api.id, types).then(onChanged)}
            onClose={close}
          />
        )}
      </UI_Dialog>
      <UI_Dialog title={`「${api.name}」の受け手の承認を外しますか`} open={open === "withdraw"} onClose={close}>
        {open === "withdraw" && (
          <Confirm
            effects={["この API を宛先にした一時トークンを、新しく出せなくなります。", "いつでも承認し直せます。"]}
            label="承認を外す"
            run={() => withdrawTokenGrantReceiver(api.id).then(onChanged)}
            onClose={close}
          />
        )}
      </UI_Dialog>
    </section>
  );
}

function ApproveForm(props: { initial: string[]; send: (types: string[]) => Promise<unknown>; onClose: () => void }) {
  const [text, setText] = useState(props.initial.join("\n"));
  const types = text.split(/\s+/).filter((t) => t !== "");
  return (
    <Confirm
      effects={[
        "この API は、一時トークンを渡したシステムの秘密を取り出せるようになります。",
        "アプリの持ち主と、動かしている場所を確かめてから承認してください。",
      ]}
      label="承認する"
      run={() => props.send(types)}
      onClose={props.onClose}
    >
      <label className="text-sm">
        <span className="mb-1 block font-medium">受け付ける操作の種類（1 行に 1 つ）</span>
        <textarea
          className="w-full rounded-md border border-slate-300 bg-white px-3 py-1.5 font-mono text-sm"
          rows={3}
          placeholder="gitlab_mcp"
          value={text}
          onChange={(e) => setText(e.target.value)}
        />
        <span className="text-xs text-slate-500">
          アプリの持ち主が決めた名前（authorization_details の type）。英小文字で始め、英小文字・数字・_ . - : だけ。
        </span>
      </label>
    </Confirm>
  );
}

function Confirm(props: { effects: string[]; label: string; run: () => Promise<unknown>; onClose: () => void; children?: React.ReactNode }) {
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");
  const run = async () => {
    setMessage("");
    setBusy(true);
    try {
      await props.run();
      props.onClose();
    } catch (err) {
      setMessage(describeApiError(err, { withFields: true }).message);
    } finally {
      setBusy(false);
    }
  };
  return (
    <div className="flex flex-col gap-4">
      <ul className="list-disc space-y-1 pl-5 text-sm text-slate-700">
        {props.effects.map((e) => (
          <li key={e}>{e}</li>
        ))}
      </ul>
      {props.children}
      {message && (
        <p role="alert" className="whitespace-pre-line text-sm text-red-600">
          {message}
        </p>
      )}
      <div className="flex justify-end gap-3">
        <button type="button" className={button} onClick={props.onClose}>
          やめる
        </button>
        <button
          type="button"
          className="rounded-md bg-sky-600 px-4 py-2 text-sm font-medium text-white hover:bg-sky-700 disabled:opacity-50"
          disabled={busy}
          onClick={run}
        >
          {props.label}
        </button>
      </div>
    </div>
  );
}
