import { reqDeleteUser, reqPatchUserIsActive, reqPatchUserIsAdmin, useMutateUsers } from "./requests";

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

  const switchActive = (userId: number, isActive: boolean, force = false) =>
    reqPatchUserIsActive(userId, isActive, force).then((res) => {
      mutateUsers();
      return res;
    });

  return { switchActive };
}

export function useLogicDeleteUser() {
  const { mutateUsers } = useMutateUsers();

  const deleteUser = (userId: number, force = false) =>
    reqDeleteUser(userId, force).then((res) => {
      mutateUsers();
      return res;
    });

  return { deleteUser };
}
