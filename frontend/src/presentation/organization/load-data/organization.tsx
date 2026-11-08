import { usePageStateUsecase } from "@/di/usecase-context";
import { OrganizationDetail } from "@/domain/organization/entity";
import { useCacheOrganization } from "../cache";

interface IPropsLoadOrganization {
  render: (props: {
    organization: OrganizationDetail;
    mutate: (
      data?: OrganizationDetail | undefined
    ) => Promise<OrganizationDetail | undefined>;
  }) => React.ReactNode;
}

export function P_Organization_LoadOrganizationFromQueryParameter(
  props: IPropsLoadOrganization
) {
  const pageState = usePageStateUsecase();
  const organizationId = pageState.getOrganizationId();

  if (!organizationId || organizationId === "") {
    return <></>;
  }

  return <LoadOrganization {...props} organizationId={organizationId} />;
}

interface IPropsLoadOrganizationData extends IPropsLoadOrganization {
  organizationId: string;
}

function LoadOrganization(props: IPropsLoadOrganizationData) {
  const cache = useCacheOrganization({
    organizationId: props.organizationId,
  });

  if (cache.isLoading) {
    return <div>Loading...</div>;
  }

  if (cache.isError) {
    return <div>Error: {cache.message}</div>;
  }

  return (
    <>{props.render({ organization: cache.data, mutate: cache.mutate })}</>
  );
}
