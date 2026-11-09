import { useUserUsecase } from "@/di/usecase-context";
import { convertSWRResponseToCache } from "@/presentation/share/cache";
import useSWR from "swr";

const PREFIX = "Authentication";

export function useCacheSignInUser() {
  const cacheKey = `${PREFIX}:Get`;
  const userUsecase = useUserUsecase();

  return convertSWRResponseToCache(
    useSWR(
      cacheKey,
      () =>
        userUsecase.getSignedInUserInfo().then((res) => {
          if (res.isError) {
            throw res;
          }
          return res.data;
        }),
      {
        dedupingInterval: 0,
      }
    )
  );
}
