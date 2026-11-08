import { reqPatchUserIsAdmin, useMutateUsers } from "./requests";

export function useLogicSwitchAdmin() {
  const { mutateUsers } = useMutateUsers();

  const switchAdmin = (userId: number, isAdmin: boolean) =>
    reqPatchUserIsAdmin(userId, isAdmin).then((res) => {
      mutateUsers();
      return res;
    });

  return { switchAdmin };
}
