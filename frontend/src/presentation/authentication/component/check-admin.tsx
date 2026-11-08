import { useCacheSignInUser } from "../cache";

export function P_Authentication_CheckAdmin(props: { children: React.JSX.Element }) {
  const cache = useCacheSignInUser();

  if (cache.isLoading) {
    return <></>;
  }

  if (cache.isError) {
    return <></>;
  }

  if (cache.data.isAdmin === false) {
    return <></>;
  }

  return <>{props.children}</>;
}
