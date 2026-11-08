import { useSWRConfig } from "swr";
import {
  TRequestOptions,
  deleteRequest,
  postRequest,
  useSWRGetRequest,
} from "../common/requests";
import { TResponseMember, TResponseOrganization } from "./types/response-types";
import { TRequestAddOrganization } from "./types/request-types";

export function useSWROrganizations(
  options?: TRequestOptions<TResponseOrganization[]>
) {
  return useSWRGetRequest<TResponseOrganization[]>(
    "/api/organizations",
    options
  );
}

export function useSWROrganizationMembers(organizationId: number) {
  return useSWRGetRequest<TResponseMember[]>(
    `/api/organizations/${organizationId}/members`
  );
}

export function useSWRParentOrganizations(
  organizationId: number,
  excludeSelf = true
) {
  return useSWRGetRequest<TResponseOrganization[]>(
    `/api/organizations/${organizationId}/parents`,
    {
      convert: (data) => {
        const d = [...data];
        if (excludeSelf) d.pop();
        return d;
      },
    }
  );
}

export function reqPostOrganizations(data: TRequestAddOrganization) {
  return postRequest<TRequestAddOrganization, TResponseOrganization>(
    `/api/organizations`,
    data
  );
}

export function reqDeleteOrganization(organizationId: number) {
  return deleteRequest<null>(`/api/organizations/${organizationId}`);
}

type TRequestAddMember = {
  user_id: number;
};

export function reqPostMember<T = TRequestAddMember>(
  organizationId: number,
  data: T
) {
  return postRequest<T, TResponseMember>(
    `/api/organizations/${organizationId}/members`,
    data
  );
}

export function reqDeleteMember(organizationId: number, memberId: number) {
  return deleteRequest<null>(
    `/api/organizations/${organizationId}/members/${memberId}`
  );
}

export function useMutateOrganizations() {
  const { mutate } = useSWRConfig();

  return {
    mutateOrganization: () => {
      mutate(`/api/organizations`);
    },
  };
}

export function useMutateMember() {
  const { mutate } = useSWRConfig();

  return {
    mutateMember: (organizationId: number) => {
      mutate(`/api/organizations/${organizationId}/members`);
      mutate(`/api/users?only_before_assign=1`);
    },
  };
}
