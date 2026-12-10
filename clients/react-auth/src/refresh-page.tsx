"use client";

import { useEffect } from "react";
import { QUERY_REDIRECT_URI } from "./env";
import {
  getSafeRedirectUrl,
  redirect,
  redirectGetNewTokenPage,
} from "./navigation";
import { requestRefresh } from "./request";

const QUERY_REFRESH_TOKEN = "refresh_token";

export function RefreshPage() {
  useEffect(() => {
    const query = new URLSearchParams(location.search);
    const refreshToken = query.get(QUERY_REFRESH_TOKEN);
    // Only allow redirects within this site to prevent open redirects.
    const redirectUri = getSafeRedirectUrl(query.get(QUERY_REDIRECT_URI));

    if (refreshToken) {
      // Remove the token from the address bar so it does not stay in the
      // browser history or leak through the Referer header.
      query.delete(QUERY_REFRESH_TOKEN);
      const search = query.toString();
      history.replaceState(
        history.state,
        "",
        `${location.pathname}${search ? `?${search}` : ""}${location.hash}`
      );

      requestRefresh(refreshToken)
        .then((_res) => {
          redirect(redirectUri ?? "/");
        })
        .catch((_err) => {
          alert(
            "トークンの取得に失敗しました。\nサーバエラーの可能性が高いです。\nシステム管理者に連絡してください。"
          );
        });
    } else {
      redirectGetNewTokenPage();
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  return <></>;
}
