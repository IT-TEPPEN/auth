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

export function reqPostUser(data: TRequestPostUser) {
  return postRequest<TRequestPostUser, TResponseUserInfo>(`/api/users`, data);
}

export function reqPostAnotherUser(data: TRequestPostAnotherUser) {
  return postRequest<TRequestPostAnotherUser, TResponseSignUp>(
    `/api/auth/users`,
    data
  );
}

export function reqPatchUser(data: TRequestPatchUser) {
  return patchRequest<TRequestPatchUser, TResponseUserInfo>(`/api/users`, data);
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
