import { reqDeleteMyToken, useMutateMyTokens } from "./requests";

export function useLogicDeleteMyToken() {
  const { mutateMyToken } = useMutateMyTokens();

  const deleteMyToken = (keyId: string) =>
    reqDeleteMyToken(keyId).then((res) => {
      mutateMyToken();
      return res;
    });

  return { deleteMyToken };
}
