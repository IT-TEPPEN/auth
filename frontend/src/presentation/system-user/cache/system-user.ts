import { useSystemUserUsecase } from "@/di/usecase-context";
import { convertSWRResponseToCache } from "@/presentation/share/cache";
import useSWR from "swr";

const PREFIX = "SystemUser";

export function useCacheSystemUser(args: { systemUserId: string }) {
  const cacheKey = `${PREFIX}:Get`;
  const systemUserUsecase = useSystemUserUsecase();

  return convertSWRResponseToCache(
    useSWR([cacheKey, args.systemUserId], ([_, systemUserId]) =>
      systemUserUsecase.get({ id: systemUserId }).then((res) => {
        if (res.isError) {
          throw res;
        }
        return res.data;
      })
    )
  );
}

export function useCacheSystemUsers() {
  const cacheKey = `${PREFIX}:List`;
  const systemUserUsecase = useSystemUserUsecase();

  return convertSWRResponseToCache(
    useSWR(cacheKey, () =>
      systemUserUsecase.list().then((res) => {
        if (res.isError) {
          throw res;
        }
        return res.data;
      })
    )
  );
}
