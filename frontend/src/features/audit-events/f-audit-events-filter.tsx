import { useState } from "react";
import { UI_Button_Base } from "@/ui/button";
import { actorTypeLabels, resources, resultLabels, targetTypes } from "./labels";
import { TAuditEventFilter, emptyFilter } from "./types";

const inputClass = "rounded border px-2 py-1";

export default function F_AuditEvents_Filter(props: {
  onApply: (f: TAuditEventFilter) => void;
  onExport: (f: TAuditEventFilter) => void;
  exporting: boolean;
}) {
  const [f, setF] = useState<TAuditEventFilter>(emptyFilter);
  const set = (key: keyof TAuditEventFilter) => (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>) =>
    setF({ ...f, [key]: e.target.value });
  const field = (label: string, input: React.ReactNode) => (
    <label className="flex flex-col gap-1 text-sm">
      {label}
      {input}
    </label>
  );

  return (
    <form
      className="flex flex-wrap items-end gap-3"
      onSubmit={(e) => {
        e.preventDefault();
        props.onApply(f);
      }}
    >
      {field("期間（から）", <input type="date" className={inputClass} value={f.from} onChange={set("from")} />)}
      {field("期間（まで）", <input type="date" className={inputClass} value={f.to} onChange={set("to")} />)}
      {field(
        "誰が（種類）",
        <select className={inputClass} value={f.actor_type} onChange={set("actor_type")}>
          <option value="">すべて</option>
          {Object.entries(actorTypeLabels).map(([v, label]) => (
            <option key={v} value={v}>
              {label}
            </option>
          ))}
        </select>
      )}
      {field("誰が（ID）", <input className={`${inputClass} w-28`} value={f.actor_id} onChange={set("actor_id")} />)}
      {field(
        "操作",
        <input
          className={`${inputClass} w-56`}
          list="audit-event-resources"
          placeholder="users: や users:create"
          value={f.action}
          onChange={set("action")}
        />
      )}
      <datalist id="audit-event-resources">
        {resources.map((r) => (
          <option key={r.value} value={r.value}>
            {r.label}
          </option>
        ))}
      </datalist>
      {field(
        "対象（種類）",
        <select className={inputClass} value={f.target_type} onChange={set("target_type")}>
          <option value="">すべて</option>
          {targetTypes.map((t) => (
            <option key={t} value={t}>
              {t}
            </option>
          ))}
        </select>
      )}
      {field("対象（ID）", <input className={`${inputClass} w-28`} value={f.target_id} onChange={set("target_id")} />)}
      {field(
        "結果",
        <select className={inputClass} value={f.result} onChange={set("result")}>
          <option value="">すべて</option>
          {Object.entries(resultLabels).map(([v, label]) => (
            <option key={v} value={v}>
              {label}
            </option>
          ))}
        </select>
      )}
      <UI_Button_Base type="submit">絞り込む</UI_Button_Base>
      <UI_Button_Base type="button" disabled={props.exporting} onClick={() => props.onExport(f)}>
        CSV で書き出す
      </UI_Button_Base>
    </form>
  );
}
