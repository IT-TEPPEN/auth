import {
  QUERY_REDIRECT_URI,
  URL_GET_TOKENS_IN_AUTH_PAGE,
  PATH_REFRESH_PAGE,
} from "./env";

export function getUrlRefreshPage(backUrl: string = location.href) {
  return `${location.protocol}//${
    location.host
  }${PATH_REFRESH_PAGE}?${QUERY_REDIRECT_URI}=${encodeURIComponent(backUrl)}`;
}

export function redirectRefreshPage(backUrl: string = location.href) {
  location.href = getUrlRefreshPage(backUrl);
}

export function redirectGetNewTokenPage(backUrl: string = location.href) {
  location.href = `${URL_GET_TOKENS_IN_AUTH_PAGE}?${QUERY_REDIRECT_URI}=${encodeURIComponent(
    backUrl
  )}`;
}

export function redirectSignInPage(backUrl: string = location.href) {
  redirectGetNewTokenPage(getUrlRefreshPage(backUrl));
}

export function redirect(url: string) {
  location.href = url;
}

/**
 * Returns the URL only when it points to the current origin (http/https).
 * Used to avoid redirecting users to an external site (open redirect).
 */
export function getSafeRedirectUrl(url: string | null): string | null {
  if (!url) return null;

  try {
    const parsed = new URL(url, location.href);

    if (
      (parsed.protocol === "http:" || parsed.protocol === "https:") &&
      parsed.origin === location.origin
    ) {
      return parsed.href;
    }
  } catch {
    // invalid URL
  }

  return null;
}
