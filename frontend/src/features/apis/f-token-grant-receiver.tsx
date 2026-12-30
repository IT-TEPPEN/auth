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
    <section aria-label="一時トークンの受け取り" className="flex flex-col gap-3 border-t border-slate-100 pt-4 text-sm">
      <div>
        <h3 className="font-medium">一時トークンの受け取り</h3>
        <p className="mt-1 text-xs text-slate-500">
          ほかのアプリから一時トークンを受け取って動く API（MCP など）に要ります。
        </p>
      </div>
      {receiver ? (
        <dl className="flex flex-col gap-2">
          <div>
            <dt className="text-xs text-slate-500">状態</dt>
            <dd>
              受け取れます
              <span className="ml-2 text-xs text-slate-500">
                認めた人：{accountLabel(receiver.approved_by)}（{displayTime(receiver.approved_at)}）
              </span>
            </dd>
          </div>
          <div>
            <dt className="text-xs text-slate-500">権限の書き方の名前（type）</dt>
            <dd className="break-all font-mono">{receiver.authorization_details_types.join("、")}</dd>
          </div>
          <div>
            <dt className="text-xs text-slate-500">許す操作</dt>
            <dd>ここでは決めません。渡す側のアプリが、一時トークンを出すたびに決めます。</dd>
          </div>
        </dl>
      ) : (
        <p>まだ受け取れません。{!admin && "使うには、管理者に頼んで認めてもらってください。"}</p>
      )}
      {admin && (
        <div className="flex gap-2">
          <button type="button" className={button} onClick={() => setOpen("approve")}>
            {receiver ? "名前を変える" : "受け取りを認める"}
          </button>
          {receiver && (
            <button type="button" className={`${button} text-red-700`} onClick={() => setOpen("withdraw")}>
              受け取りを止める
            </button>
          )}
        </div>
      )}
      <UI_Dialog
        title={receiver ? "権限の書き方の名前を変える" : `「${api.name}」に一時トークンの受け取りを認めますか`}
        open={open === "approve"}
        onClose={close}
      >
        {open === "approve" && (
          <ApproveForm
            initial={receiver?.authorization_details_types ?? []}
            send={(types) => approveTokenGrantReceiver(api.id, types).then(onChanged)}
            onClose={close}
          />
        )}
      </UI_Dialog>
      <UI_Dialog title={`「${api.name}」の一時トークンの受け取りを止めますか`} open={open === "withdraw"} onClose={close}>
        {open === "withdraw" && (
          <Confirm
            effects={["この API を宛先にした一時トークンを、新しく出せなくなります。", "いつでも認め直せます。"]}
            label="受け取りを止める"
            run={() => withdrawTokenGrantReceiver(api.id).then(onChanged)}
            onClose={close}
          />
        )}
      </UI_Dialog>
    </section>
  );
}

function ApproveForm(props: { initial: string[]; send: (types: string[]) => Promise<unknown>; onClose: () => void }) {
  const changing = props.initial.length > 0;
  const [names, setNames] = useState(changing ? props.initial : [""]);
  const typed = names.map((n) => n.trim()).filter((n) => n !== "");
  return (
    <Confirm
      effects={
        changing
          ? []
          : [
              "認めると、この API は、一時トークンを渡したアプリの秘密（GitLab のトークンなど）を取り出せます。",
              "持ち主と、動かしている場所を確かめてから認めてください。",
            ]
      }
      label={changing ? "保存する" : "認める"}
      run={() => props.send(typed)}
      onClose={props.onClose}
    >
      <fieldset className="flex flex-col gap-2 text-sm">
        <legend className="mb-1 font-medium">権限の書き方の名前（type）</legend>
        <p className="text-xs text-slate-500">
          この API の持ち主が決めた名前を入れます（例：gitlab_mcp）。普通は 1 つです。英小文字で始め、英小文字・数字・_ . - : だけ。
        </p>
        {names.map((name, i) => (
          <div key={i} className="flex items-center gap-2">
            <input
              aria-label={`名前 ${i + 1}`}
              className="w-full rounded-md border border-slate-300 bg-white px-3 py-1.5 font-mono text-sm"
              type="text"
              value={name}
              onChange={(e) => setNames(names.map((n, at) => (at === i ? e.target.value : n)))}
            />
            {names.length > 1 && (
              <button type="button" className="shrink-0 text-xs text-red-700 hover:underline" onClick={() => setNames(names.filter((_, at) => at !== i))}>
                {`名前 ${i + 1} を消す`}
              </button>
            )}
          </div>
        ))}
        <div>
          <button type="button" className="text-xs text-sky-700 hover:underline" onClick={() => setNames([...names, ""])}>
            別の書き方の名前も足す
          </button>
        </div>
      </fieldset>
      <div className="rounded-md bg-slate-50 p-3 text-xs text-slate-600">
        <p>どの操作を許すかは、ここでは決めません。渡す側のアプリが、一時トークンを出すたびに書きます。</p>
        <p className="mt-2">一時トークンを出すときの例（ここで決めるのは type だけ）：</p>
        <pre className="mt-1 whitespace-pre-wrap break-all font-mono">
          {"{ "}
          <b className="text-slate-900">{`"type": "${typed[0] ?? "gitlab_mcp"}"`}</b>
          {', "issues": [123], "actions": ["get_issue"] }'}
        </pre>
      </div>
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
      {props.effects.length > 0 && (
        <ul className="list-disc space-y-1 pl-5 text-sm text-slate-700">
          {props.effects.map((e) => (
            <li key={e}>{e}</li>
          ))}
        </ul>
      )}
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
