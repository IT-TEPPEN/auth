import axios, { AxiosRequestConfig, AxiosResponse } from "axios";
import { AxiosErrorResponse } from "./types";
import useSWR from "swr";

export type TRequestOptions<T, U = T> = {
  onSuccess?: (res: AxiosResponse<T>) => void;
  convert?: (res: T) => U;
  onError?: (err: AxiosErrorResponse) => void;
};

export function getRequest<T>(url: string, config?: AxiosRequestConfig) {
  return axios.get<T>(url, config);
}

export function useSWRGetRequest<T, U = T>(
  url: string,
  options?: TRequestOptions<T, U>
) {
  return useSWR<U>(url, (url: string) =>
    getRequest<T>(url)
      .then((res) => {
        options?.onSuccess && options.onSuccess(res);
        return res.data;
      })
      .then((data) => {
        return options?.convert ? options.convert(data) : (data as unknown as U);
      })
      .catch((err: AxiosErrorResponse) => {
        options?.onError && options.onError(err);
        throw err;
      })
  );
}

export function postRequest<T, U>(url: string, data?: T) {
  return axios.post<U>(url, data);
}

export function patchRequest<T, U>(url: string, data?: T) {
  return axios.patch<U>(url, data);
}

export function putRequest<T, U>(url: string, data?: T) {
  return axios.put<U>(url, data);
}

export function deleteRequest<T = null>(url: string) {
  return axios.delete<T>(url);
}
