import { describeApiError } from "@/features/common/api-error";
import { useLogicDeleteMyToken } from "./logics";
import { useSWRMyTokens } from "./requests";
import { TResponseSession } from "./types/response-types";

export default function F_Tokens_Sessions() {
  const { data, mutate } = useSWRMyTokens();
  const { deleteMyToken } = useLogicDeleteMyToken();

  if (!data) return <></>;

  const signOut = (row: TResponseSession) => {
    const expires = new Date(row.token_exp).toLocaleString();
    if (!confirm(`${row.usecase}から強制サインアウトさせます。よろしいですか。\n\n識別子: ${row.key}\nリフレッシュ期限: ${expires}\n`)) return;
    deleteMyToken(row.key)
      .then(() => mutate())
      .catch((err) => alert(describeApiError(err).message));
  };

  return (
    <section aria-labelledby="sessions">
      <h2 id="sessions" className="font-bold text-slate-900">
        サインイン中のサイト
      </h2>
      <p className="mt-1 text-sm text-slate-600">サイトごとに、サインアウトさせられます。</p>
      {data.length === 0 ? (
        <p className="mt-4 rounded-lg border border-dashed border-slate-300 p-6 text-center text-sm text-slate-500">
          サインイン中のサイトはありません。
        </p>
      ) : (
        <ul aria-labelledby="sessions" className="mt-4 divide-y divide-slate-100 rounded-lg border border-slate-200 bg-white">
          {data.map((row) => (
            <li key={row.key} className="flex items-center gap-5 px-5 py-4">
              <div className="min-w-0 flex-1">
                <h3 className="truncate font-medium text-slate-900">{row.usecase}</h3>
                <p className="mt-0.5 text-xs text-slate-500">期限 {new Date(row.token_exp).toLocaleString()}</p>
                <p className="mt-0.5 truncate font-mono text-xs text-slate-400" title={row.key}>
                  {row.key}
                </p>
              </div>
              <button
                type="button"
                aria-label={`${row.usecase} からサインアウトさせる`}
                className="shrink-0 whitespace-nowrap rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm text-red-700 hover:border-red-300 hover:bg-red-50"
                onClick={() => signOut(row)}
              >
                サインアウト
              </button>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
