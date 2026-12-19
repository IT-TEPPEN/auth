import useSWR from "swr";
import { getRequest, patchRequest, postRequest } from "../common/requests";
import { TApi, TApiChange, TNewApi } from "./types";

const apisUrl = "/api/v3/apis";

// In the order they were registered, not paged.
export function useSWRApis() {
  return useSWR<TApi[]>(apisUrl, (url: string) => getRequest<{ items: TApi[] }>(url).then((res) => res.data.items));
}

export function createApi(body: TNewApi) {
  return postRequest<TNewApi, TApi>(apisUrl, body);
}

// version is the one the change was made on; the API refuses it if the API has changed since.
export function changeApi(id: string, body: TApiChange) {
  return patchRequest<TApiChange, TApi>(`${apisUrl}/${encodeURIComponent(id)}`, body);
}
