import { Link, usePathname } from "@/infrastructure/share/lib/navigation";

const TABS = [
  { path: "/admin/users", label: "ユーザー" },
  { path: "/admin/organizations", label: "組織" },
  { path: "/admin/sites", label: "連携サイト" },
  { path: "/admin/apis", label: "API" },
  { path: "/admin/audit-events", label: "監査ログ" },
];

// The admin pages share one tab bar, so moving between them takes one click (no menu page in between).
export default function AdminMenuLayout({ children }: { children: React.ReactNode }) {
  const pathname = usePathname();

  return (
    <div className="mx-auto max-w-7xl px-5">
      <div className="mt-6 flex items-end justify-between border-b border-slate-200">
        <nav aria-label="管理者メニュー" className="flex gap-1">
          {TABS.map((tab) => {
            const current = pathname === tab.path;
            return (
              <Link
                key={tab.path}
                href={tab.path}
                className={
                  "-mb-px border-b-2 px-4 py-2 text-sm " +
                  (current
                    ? "border-sky-600 font-bold text-sky-700"
                    : "border-transparent text-slate-600 hover:border-slate-300 hover:text-slate-900")
                }
              >
                {tab.label}
              </Link>
            );
          })}
        </nav>
      </div>

      <div className="mt-6 mb-10">{children}</div>
    </div>
  );
}
