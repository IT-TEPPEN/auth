import { useSWRConfig } from "swr";
import {
  patchRequest,
  postRequest,
  useSWRGetRequest,
} from "../common/requests";
import {
  TRequestPatchUser,
  TRequestPostAnotherUser,
  TRequestPostUser,
} from "./types/request-types";
import { TResponseUserInfo } from "./types/response-types";
import { TResponseSignUp } from "../authentication/types/response-types";

export function useSWRUsers() {
  return useSWRGetRequest<TResponseUserInfo[]>("/api/users");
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

export function useMutateUsers() {
  const { mutate } = useSWRConfig();

  return {
    mutateUsers: () => {
      mutate(`/api/users`);
    },
  };
}
