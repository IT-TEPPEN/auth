import { KEY_ACCESS_TOKEN, KEY_REFRESH_TOKEN } from "./env";

export function getAccessToken() {
  return localStorage.getItem(KEY_ACCESS_TOKEN);
}

export function getRefreshToken() {
  return localStorage.getItem(KEY_REFRESH_TOKEN);
}

export function setTokens(accessToken: string, refreshToken: string) {
  localStorage.setItem(KEY_ACCESS_TOKEN, accessToken);
  localStorage.setItem(KEY_REFRESH_TOKEN, refreshToken);
}

export function clearTokens() {
  localStorage.removeItem(KEY_ACCESS_TOKEN);
  localStorage.removeItem(KEY_REFRESH_TOKEN);
}
