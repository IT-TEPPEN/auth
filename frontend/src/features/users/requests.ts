import { isAxiosError } from "axios";
import { useSWRConfig } from "swr";
import {
  deleteRequest,
  patchRequest,
  postRequest,
  useSWRGetRequest,
} from "../common/requests";
import {
  TRequestPatchUser,
  TRequestPostAnotherUser,
  TRequestPostUser,
} from "./types/request-types";
import { TResponseUserInfo, TUserStatus } from "./types/response-types";
import { TResponseSignUp } from "../authentication/types/response-types";

// The API lists active users unless asked for another status (ADR-013).
export function useSWRUsers(status: TUserStatus = "active") {
  return useSWRGetRequest<TResponseUserInfo[]>(
    status === "active" ? "/api/users" : `/api/users?status=${status}`
  );
}

export function useSWRUsersNotBelongOrganization() {
  return useSWRGetRequest<TResponseUserInfo[]>(
    "/api/users?only_before_assign=1"
  );
}

// The PHS number is optional: a blank field is sent as null, which the API stores as none.
function withOptionalPhs<T extends { phs_number?: string | null }>(data: T): T {
  const phs = data.phs_number?.trim();
  return { ...data, phs_number: phs ? phs : null };
}

export function reqPostUser(data: TRequestPostUser) {
  return postRequest<TRequestPostUser, TResponseUserInfo>(`/api/users`, withOptionalPhs(data));
}

export function reqPostAnotherUser(data: TRequestPostAnotherUser) {
  return postRequest<TRequestPostAnotherUser, TResponseSignUp>(
    `/api/auth/users`,
    withOptionalPhs(data)
  );
}

export function reqPatchUser(data: TRequestPatchUser) {
  return patchRequest<TRequestPatchUser, TResponseUserInfo>(`/api/users`, withOptionalPhs(data));
}

export function reqPatchUserIsAdmin(userId: number, isAdmin: boolean) {
  return patchRequest<undefined, TResponseUserInfo>(
    `/api/users/${userId}/admin/${isAdmin ? 1 : 0}`
  );
}

// force also stops the system users that only this user manages (ADR-013) and leaves such groups and
// apps without an active manager or owner (ADR-022, ADR-026); without it, the API refuses with 409 and lists them (see
// unmanagedOf).
export function reqPatchUserIsActive(userId: number, isActive: boolean, force = false) {
  return patchRequest<undefined, TResponseUserInfo>(
    `/api/users/${userId}/active/${isActive ? 1 : 0}${force ? "?force=1" : ""}`
  );
}

// force also deletes the system users that only this user manages (ADR-013).
// The user leaves every group and stops owning apps, so that those only this user manages or owns are
// left without anyone (ADR-022, ADR-026).
export function reqDeleteUser(userId: number, force = false) {
  return deleteRequest<TResponseUserInfo>(`/api/users/${userId}${force ? "?force=1" : ""}`);
}

// What a refused deactivation or deletion would leave without an active manager (ADR-013, ADR-022) or
// owner (ADR-026).
export type TUnmanaged = {
  systemUsers: { id: string; app_id: string; name: string }[];
  groups: { id: string; name: string }[];
  apps: { id: string; name: string }[];
};

// The refusal names all of them at once (groups and apps only where there are some); null for any other error.
export function unmanagedOf(err: unknown): TUnmanaged | null {
  if (!isAxiosError(err) || err.response?.status !== 409) return null;
  const data = err.response.data as { system_users?: unknown; groups?: unknown; apps?: unknown };
  if (!Array.isArray(data?.system_users)) return null;
  return {
    systemUsers: data.system_users as TUnmanaged["systemUsers"],
    groups: Array.isArray(data.groups) ? (data.groups as TUnmanaged["groups"]) : [],
    apps: Array.isArray(data.apps) ? (data.apps as TUnmanaged["apps"]) : [],
  };
}

// The lines of a confirmation that name them.
export function unmanagedLines(u: TUnmanaged): string {
  return [
    ...(u.systemUsers.length > 0 ? ["システムユーザー：", ...u.systemUsers.map((s) => `・${s.name}（${s.id}）`)] : []),
    ...(u.groups.length > 0 ? ["グループ：", ...u.groups.map((g) => `・${g.name}`)] : []),
    ...(u.apps.length > 0 ? ["アプリ：", ...u.apps.map((a) => `・${a.name}（${a.id}）`)] : []),
  ].join("\n");
}

export function useMutateUsers() {
  const { mutate } = useSWRConfig();

  return {
    // Every list of users: changing a user's status moves it from one list to another.
    mutateUsers: () => {
      mutate((key) => typeof key === "string" && key.startsWith("/api/users"));
    },
  };
}
