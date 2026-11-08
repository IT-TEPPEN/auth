import { SystemUser } from "@/domain/system-user/entity";
import { useCacheSystemUsers } from "../cache";

interface IPropsLoadSystemUsers {
  render: (props: { systemUsers: SystemUser[] }) => React.ReactNode;
}

export function P_SystemUser_LoadSystemUsers(props: IPropsLoadSystemUsers) {
  const cache = useCacheSystemUsers();

  if (cache.isLoading) {
    return <div>Loading...</div>;
  }

  if (cache.isError) {
    return <div>Error: {cache.message}</div>;
  }

  const data = cache.data;

  return <>{props.render({ systemUsers: data })}</>;
}
