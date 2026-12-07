import { describeApiError } from "@/features/common/api-error";
import { UI_Button_Base } from "@/ui/button";
import { actorText, resultLabels, targetText } from "./labels";
import { useSWRAuditEvents } from "./requests";
import { TAuditEventFilter } from "./types";

export default function F_AuditEvents_Table(props: { filter: TAuditEventFilter }) {
  const { data, error, size, setSize, isValidating } = useSWRAuditEvents(props.filter);

  if (error) return <p className="text-red-600">{describeApiError(error).message}</p>;
  if (!data) return <p>読み込み中…</p>;

  const events = data.flatMap((page) => page.events);
  const more = data[data.length - 1]?.next_before_id != null;

  if (events.length === 0) return <p>条件に合う記録はありません。</p>;

  return (
    <>
      <table className="w-full text-sm">
        <thead>
          <tr className="border-b text-left">
            <th className="p-2">日時</th>
            <th className="p-2">誰が</th>
            <th className="p-2">操作</th>
            <th className="p-2">対象</th>
            <th className="p-2">結果</th>
            <th className="p-2">IP</th>
            <th className="p-2">詳細</th>
          </tr>
        </thead>
        <tbody>
          {events.map((e) => (
            <tr key={e.id} className="border-b align-top">
              <td className="p-2 whitespace-nowrap">{new Date(e.occurred_at).toLocaleString()}</td>
              <td className="p-2">{actorText(e)}</td>
              <td className="p-2 font-mono">{e.action}</td>
              <td className="p-2">{targetText(e)}</td>
              <td className="p-2 whitespace-nowrap">
                {resultLabels[e.result] ?? e.result}
                {e.reason ? `（${e.reason}）` : ""}
              </td>
              <td className="p-2">{e.ip}</td>
              <td className="p-2">
                {Object.keys(e.details).length > 0 && (
                  <details>
                    <summary className="cursor-pointer">表示</summary>
                    <pre className="whitespace-pre-wrap text-xs">{JSON.stringify(e.details, null, 2)}</pre>
                  </details>
                )}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
      {more && (
        <div className="mt-3 flex justify-center">
          <UI_Button_Base type="button" disabled={isValidating} onClick={() => setSize(size + 1)}>
            さらに読み込む
          </UI_Button_Base>
        </div>
      )}
    </>
  );
}
