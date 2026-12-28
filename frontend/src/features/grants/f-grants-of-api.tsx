import { describeApiError } from "@/features/common/api-error";
import { useAccountLabel } from "@/features/users/account-label";
import { useGrantAction } from "./action";
import { modeLabel } from "./labels";
import { F_Grants_StatusBadge } from "./status-badge";
import { approveGrant, rejectGrant, revokeGrant, useSWRApiGrants } from "./requests";
import { TGrant } from "./types";

const smallButton = "whitespace-nowrap text-xs hover:underline disabled:opacity-50";
const displayDate = (at: string) => new Date(at).toLocaleDateString();

// The apps that asked for the API's scopes, for those who decide on them (ADR-026 §3).
export default function F_Grants_OfApi(props: { apiId: string }) {
  const { data: grants, error: loadError, mutate } = useSWRApiGrants(props.apiId);
  const accountLabel = useAccountLabel((grants ?? []).map((g) => g.requested_by));
  const { run, error, sending } = useGrantAction(mutate);

  if (loadError) {
    return (
      <p role="alert" className="text-sm text-red-600">
        {describeApiError(loadError).message}
      </p>
    );
  }
  if (!grants) return <></>;
  if (grants.length === 0) return <p className="text-sm text-slate-500">申し込みはまだありません。</p>;

  const revoke = (g: TGrant) => {
    if (confirm(`アプリ「${g.app.name}」の ${g.scope}（${modeLabel[g.mode]}）を取り消しますか。`)) run(() => revokeGrant(g.id));
  };

  return (
    <div className="flex flex-col gap-2">
      {error && (
        <p role="alert" className="text-sm text-red-600">
          {error}
        </p>
      )}
      <table aria-label="申し込み" className="w-full text-left text-sm">
        <thead className="text-xs text-slate-500">
          <tr>
            <th className="py-1 font-normal">アプリ</th>
            <th className="py-1 font-normal">スコープ</th>
            <th className="py-1 font-normal">使い方</th>
            <th className="py-1 font-normal">状態</th>
            <th className="py-1 font-normal">申し込み</th>
            <th className="py-1 font-normal">
              <span className="sr-only">操作</span>
            </th>
          </tr>
        </thead>
        <tbody className="divide-y divide-slate-100">
          {grants.map((g) => (
            <tr key={g.id}>
              <td className="py-1.5 pr-3">{g.app.name}</td>
              <td className="py-1.5 pr-3 font-mono">{g.scope}</td>
              <td className="py-1.5 pr-3 whitespace-nowrap">{modeLabel[g.mode]}</td>
              <td className="py-1.5 pr-3">
                <F_Grants_StatusBadge grant={g} />
              </td>
              <td className="py-1.5 pr-3 text-xs text-slate-500">
                {displayDate(g.requested_at)} {accountLabel(g.requested_by)}
              </td>
              <td className="py-1.5">
                <div className="flex justify-end gap-3">
                  {/* Approving one approved because the app is approved makes it work without the app's approval. */}
                  {(g.status !== "approved" || g.approved_by_policy === "on_request_by_approved_app") && (
                    <button
                      type="button"
                      className={`${smallButton} text-emerald-700`}
                      disabled={sending}
                      aria-label={`${g.app.name} の ${g.scope}（${modeLabel[g.mode]}）を許す`}
                      onClick={() => run(() => approveGrant(g.id))}
                    >
                      許す
                    </button>
                  )}
                  {g.status === "requested" && (
                    <button
                      type="button"
                      className={`${smallButton} text-slate-700`}
                      disabled={sending}
                      aria-label={`${g.app.name} の ${g.scope}（${modeLabel[g.mode]}）を断る`}
                      onClick={() => run(() => rejectGrant(g.id))}
                    >
                      断る
                    </button>
                  )}
                  <button
                    type="button"
                    className={`${smallButton} text-red-700`}
                    disabled={sending}
                    aria-label={`${g.app.name} の ${g.scope}（${modeLabel[g.mode]}）を取り消す`}
                    onClick={() => revoke(g)}
                  >
                    取り消す
                  </button>
                </div>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
