import { URL_GET_USER_INFO, HOST_RESOURCE_APP } from "./env";
import { axiosPrivateNoRedirect } from "./request";
import useSWR, { SWRResponse, useSWRConfig } from "swr";
import { TAccessTokenPayload } from "./types";
import { useCallback } from "react";
import { clearTokens } from "./storage";

export {
  getUrlRefreshPage,
  redirectRefreshPage,
  redirectGetNewTokenPage,
  redirectSignInPage,
  redirect,
  getSafeRedirectUrl,
} from "./navigation";
export {
  getAccessToken,
  getRefreshToken,
  setTokens,
  clearTokens,
} from "./storage";
export { requestRefresh } from "./request";

const KEY_USER_INFO = `${URL_GET_USER_INFO}?usecase=${encodeURIComponent(
  HOST_RESOURCE_APP
)}`;

export function useSWRGetUserInfo(): SWRResponse<TAccessTokenPayload> {
  return useSWR<TAccessTokenPayload>(
    KEY_USER_INFO,
    (url: string) => axiosPrivateNoRedirect.get(url).then((res) => res.data),
    {
      errorRetryCount: 1,
      // The app's global SWRConfig must not turn this into a suspending hook.
      suspense: false,
    }
  );
}

export function useSignOut() {
  const { mutate } = useSWRConfig();

  return {
    signOut: useCallback(() => {
      clearTokens();
      mutate(KEY_USER_INFO);
    }, [mutate]),
  };
}
