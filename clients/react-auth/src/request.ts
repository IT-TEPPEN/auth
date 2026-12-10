import mem from "mem";
import axios from "axios";
import { HOST_RESOURCE_APP, URL_REFRESH_API } from "./env";
import { getAccessToken, getRefreshToken, setTokens } from "./storage";
import { redirectSignInPage } from "./navigation";

export const axiosPublic = axios.create({});

export function requestRefresh(refreshToken: string) {
  return axiosPublic
    .post(
      URL_REFRESH_API,
      { usecase: HOST_RESOURCE_APP },
      { headers: { Authorization: `Bearer ${refreshToken}` } }
    )
    .then((res) => {
      setTokens(res.data.access_token, res.data.refresh_token);
      return res;
    });
}

export const axiosPrivate = axios.create({});

export const axiosPrivateNoRedirect = axios.create({});

const refreshTokenFn = async (onErrorRedirectSignIn = false) => {
  const refreshToken = getRefreshToken();

  if (refreshToken) {
    return requestRefresh(refreshToken)
      .then((res) => {
        return res.data.access_token;
      })
      .catch((error) => {
        onErrorRedirectSignIn && redirectSignInPage();
        return "";
      });
  } else {
    onErrorRedirectSignIn && redirectSignInPage();
    return "";
  }
};

const maxAge = 10000;

export const memoizedRefreshToken = mem(refreshTokenFn, {
  maxAge,
});

axiosPrivate.interceptors.request.use(
  async (config) => {
    const accessToken = getAccessToken();

    if (accessToken) {
      config.headers.Authorization = `Bearer ${accessToken}`;
    }

    return config;
  },
  (error) => Promise.reject(error)
);

axiosPrivateNoRedirect.interceptors.request.use(
  async (config) => {
    const accessToken = getAccessToken();

    if (accessToken) {
      config.headers.Authorization = `Bearer ${accessToken}`;
    }

    return config;
  },
  (error) => Promise.reject(error)
);

axiosPrivate.interceptors.response.use(
  (response) => response,
  async (error) => {
    const config = error?.config;

    if (error?.response?.status === 401 && !config?.sent) {
      config.sent = true;

      const accessToken = await memoizedRefreshToken(true);

      if (accessToken === "") {
        return Promise.reject(error);
      }

      if (accessToken) {
        config.headers = {
          ...config.headers,
          authorization: `Bearer ${accessToken}`,
        };
      }

      return axios(config);
    }
    return Promise.reject(error);
  }
);

axiosPrivateNoRedirect.interceptors.response.use(
  (response) => response,
  async (error) => {
    const config = error?.config;

    if (error?.response?.status === 401 && !config?.sent) {
      config.sent = true;

      const accessToken = await memoizedRefreshToken();

      if (accessToken === "") {
        return Promise.reject(error);
      }

      if (accessToken) {
        config.headers = {
          ...config.headers,
          authorization: `Bearer ${accessToken}`,
        };
      }

      return axios(config);
    }

    return Promise.reject(error);
  }
);
