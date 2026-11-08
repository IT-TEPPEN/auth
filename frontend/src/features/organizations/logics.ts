import {
  reqDeleteMember,
  reqDeleteOrganization,
  reqPostMember,
  reqPostOrganizations,
  useMutateMember,
  useMutateOrganizations,
} from "./requests";
import { TRequestAddOrganization } from "./types/request-types";

export function useLogicAddOrganization() {
  const { mutateOrganization } = useMutateOrganizations();

  const addOrganization = (data: TRequestAddOrganization) =>
    reqPostOrganizations(data).then((res) => {
      mutateOrganization();
      return res;
    });

  return { addOrganization };
}

export function useLogicDeleteOrganization() {
  const { mutateOrganization } = useMutateOrganizations();

  const deleteOrganization = (organizationId: number) =>
    reqDeleteOrganization(organizationId).then((res) => {
      mutateOrganization();
      return res;
    });

  return { deleteOrganization };
}

export function useLogicAddMember(organizationId: number) {
  const { mutateMember } = useMutateMember();

  const addMember = (memberId: number) =>
    reqPostMember(organizationId, {
      user_id: memberId,
    }).then((res) => {
      mutateMember(organizationId);
      return res;
    });

  return { addMember };
}

export function useLogicDeleteMember(organizationId: number, memberId: number) {
  const { mutateMember } = useMutateMember();

  const deleteMember = () =>
    reqDeleteMember(organizationId, memberId).then((res) => {
      mutateMember(organizationId);
      return res;
    });

  return { deleteMember };
}
