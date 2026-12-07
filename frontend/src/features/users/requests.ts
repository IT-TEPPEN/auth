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

// force also stops the system users that only this user manages (ADR-013); without it, the API
// refuses with 409 and lists them (see unmanagedSystemUsers).
export function reqPatchUserIsActive(userId: number, isActive: boolean, force = false) {
  return patchRequest<undefined, TResponseUserInfo>(
    `/api/users/${userId}/active/${isActive ? 1 : 0}${force ? "?force=1" : ""}`
  );
}

// force also deletes the system users that only this user manages, with their access keys (ADR-013).
export function reqDeleteUser(userId: number, force = false) {
  return deleteRequest<TResponseUserInfo>(`/api/users/${userId}${force ? "?force=1" : ""}`);
}

export type TUnmanagedSystemUser = { id: string; username: string };

// The system users a refused deactivation would leave without an active manager, or null for any other error.
export function unmanagedSystemUsers(err: unknown): TUnmanagedSystemUser[] | null {
  if (!isAxiosError(err) || err.response?.status !== 409) return null;
  const users = (err.response.data as { system_users?: unknown })?.system_users;
  return Array.isArray(users) ? (users as TUnmanagedSystemUser[]) : null;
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
