import { Link } from "react-router";

export type TTab = { to: string; label: string; count?: number; current: boolean };

// Tabs that are links, so each tab has its own URL and the browser's back button works.
export function UI_Tabs_Links(props: { label: string; tabs: TTab[] }) {
  return (
    <nav aria-label={props.label} className="flex gap-1 border-b border-slate-200">
      {props.tabs.map((tab) => (
        <Link
          key={tab.to}
          to={tab.to}
          aria-current={tab.current ? "page" : undefined}
          className={
            "-mb-px flex items-center border-b-2 px-4 py-2 text-sm " +
            (tab.current
              ? "border-sky-600 font-bold text-sky-700"
              : "border-transparent text-slate-600 hover:border-slate-300 hover:text-slate-900")
          }
        >
          {tab.label}
          {tab.count !== undefined && (
            <span className="ml-1.5 rounded-full bg-slate-200 px-2 text-xs font-normal text-slate-700">{tab.count}</span>
          )}
        </Link>
      ))}
    </nav>
  );
}
