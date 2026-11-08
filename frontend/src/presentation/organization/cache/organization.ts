import { useOrganizationUsecase } from "@/di/usecase-context";
import { convertSWRResponseToCache } from "@/presentation/share/cache";
import useSWR from "swr";

const PREFIX = "Organization";

export function useCacheOrganizations() {
  const cacheKey = `${PREFIX}:List`;
  const organizationUsecase = useOrganizationUsecase();

  return convertSWRResponseToCache(
    useSWR(cacheKey, () =>
      organizationUsecase.list().then((res) => {
        if (res.isError) {
          throw res;
        }
        return res.data;
      })
    )
  );
}

export function useCacheOrganization(args: { organizationId: string }) {
  const cacheKey = `${PREFIX}:Get`;
  const organizationUsecase = useOrganizationUsecase();

  return convertSWRResponseToCache(
    useSWR([cacheKey, args.organizationId], ([_, organizationId]) =>
      organizationUsecase.get(organizationId).then((res) => {
        if (res.isError) {
          throw res;
        }
        return res.data;
      })
    )
  );
}
