import useSWR from "swr";
import { getRequest } from "../common/requests";
import { useSWRUsers } from "./requests";
import { TResponseUserInfo, TUserStatus } from "./types/response-types";

export const userLabel = (u: TResponseUserInfo) => (u.name ? `${u.name}（${u.email}）` : u.email);

const statusLabels: Record<TUserStatus, string> = { active: "", deactivated: "（無効）", deleted: "（削除済み）" };

// Labels the accounts of ids. The users list leaves out the deactivated and deleted (ADR-013), and the
// startup admin though active, so the accounts missing from it are asked for one by one. Until an
// account is known, and if it cannot be read, its label is only its ID.
export function useAccountLabel(ids: number[]): (id: number) => string {
  const { data: users } = useSWRUsers();
  const known = new Map((users ?? []).map((u) => [u.id, u]));
  const missing = users ? [...new Set(ids)].filter((id) => !known.has(id)).sort((a, b) => a - b) : [];
  const { data: others } = useSWR(missing.length > 0 ? ["accounts", ...missing] : null, () => findUsers(missing), {
    keepPreviousData: true,
  });
  for (const u of others ?? []) known.set(u.id, u);

  return (id) => {
    const u = known.get(id);
    return u ? `${userLabel(u)}${statusLabels[u.status ?? "active"]}` : `ユーザー ID ${id}`;
  };
}

async function findUsers(ids: number[]): Promise<TResponseUserInfo[]> {
  const found = await Promise.allSettled(ids.map((id) => getRequest<TResponseUserInfo>(`/api/users/${id}`)));
  return found.flatMap((r) => (r.status === "fulfilled" ? [r.value.data] : []));
}
