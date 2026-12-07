import { reqPatchUserIsActive, reqPatchUserIsAdmin, useMutateUsers } from "./requests";

export function useLogicSwitchAdmin() {
  const { mutateUsers } = useMutateUsers();

  const switchAdmin = (userId: number, isAdmin: boolean) =>
    reqPatchUserIsAdmin(userId, isAdmin).then((res) => {
      mutateUsers();
      return res;
    });

  return { switchAdmin };
}

export function useLogicSwitchActive() {
  const { mutateUsers } = useMutateUsers();

  const switchActive = (userId: number, isActive: boolean) =>
    reqPatchUserIsActive(userId, isActive).then((res) => {
      mutateUsers();
      return res;
    });

  return { switchActive };
}
