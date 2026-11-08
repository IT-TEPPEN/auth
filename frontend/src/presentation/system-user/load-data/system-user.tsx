import { usePageStateUsecase } from "@/di/usecase-context";
import { SystemUser } from "@/domain/system-user/entity";
import { useCacheSystemUser } from "../cache";

interface IPropsLoadSystemUser {
  render: (props: {
    systemUser: SystemUser;
    mutate: (data?: SystemUser | undefined) => Promise<SystemUser | undefined>;
  }) => React.ReactNode;
}

export function P_SystemUser_LoadSystemUserFromQueryParameter(
  props: IPropsLoadSystemUser
) {
  const pageState = usePageStateUsecase();
  const systemUserId = pageState.getSystemUserId();

  if (!systemUserId || systemUserId === "") {
    return <></>;
  }

  return <LoadSystemUser {...props} systemUserId={systemUserId} />;
}

interface IPropsLoadSystemUserData extends IPropsLoadSystemUser {
  systemUserId: string;
}

function LoadSystemUser(props: IPropsLoadSystemUserData) {
  const cache = useCacheSystemUser({
    systemUserId: props.systemUserId,
  });

  if (cache.isLoading) {
    return <div>Loading...</div>;
  }

  if (cache.isError) {
    return <div>Error: {cache.message}</div>;
  }

  return <>{props.render({ systemUser: cache.data, mutate: cache.mutate })}</>;
}
