import { useSWRUsers } from "./requests";
import { TResponseUserInfo } from "./types/response-types";

export const userLabel = (u: TResponseUserInfo) => (u.name ? `${u.name}（${u.email}）` : u.email);

// The users list has active users only, so an account missing from it is deactivated or deleted
// (ADR-013) and is shown by its ID.
export function useAccountLabel(): (id: number) => string {
  const users = useSWRUsers();
  const byId = new Map((users.data ?? []).map((u) => [u.id, u]));
  return (id) => {
    const u = byId.get(id);
    return u ? userLabel(u) : `ユーザー ID ${id}（無効か削除済み）`;
  };
}
