export const KEY_ACCESS_TOKEN = process.env.KEY_ACCESS_TOKEN ?? "access_token";
export const KEY_REFRESH_TOKEN =
  process.env.KEY_REFRESH_TOKEN ?? "refresh_token";
export const PATH_REFRESH_PAGE = process.env.PATH_REFRESH_PAGE ?? "/refresh";
const hostResourceApp = process.env.HOST_RESOURCE_APP;
const hostAuthApp = process.env.HOST_AUTH_APP;
export const PROTOCOL_AUTH_APP = process.env.PROTOCOL_AUTH_APP ?? "https";
export const PORT_AUTH_APP = process.env.PORT_AUTH_APP ?? "";

if (!hostResourceApp) {
  throw new Error("環境変数 HOST_RESOURCE_APP は必須です。");
}

if (!hostAuthApp) {
  throw new Error("環境変数 HOST_AUTH_APP は必須です。");
}

export const HOST_RESOURCE_APP: string = hostResourceApp;
export const HOST_AUTH_APP: string = hostAuthApp;

export const URL_AUTH_BASE = `${PROTOCOL_AUTH_APP}://${HOST_AUTH_APP}${
  PORT_AUTH_APP === "" ? "" : `:${PORT_AUTH_APP}`
}`;
export const URL_REFRESH_API = `${URL_AUTH_BASE}/api/tokens/refresh`;
export const URL_GET_TOKENS_IN_AUTH_PAGE = `${URL_AUTH_BASE}/get-tokens`;
export const URL_GET_USER_INFO = `${URL_AUTH_BASE}/api/auth/sign-in-from-token`;
export const QUERY_REDIRECT_URI = "redirect_uri";
