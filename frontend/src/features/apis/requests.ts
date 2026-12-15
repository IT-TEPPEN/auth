import useSWR from "swr";
import { getRequest, postRequest } from "../common/requests";
import { TApi, TRegisterApi } from "./types";

const apisUrl = "/api/v3/apis";

// In the order they were registered, not paged.
export function useSWRApis() {
  return useSWR<TApi[]>(apisUrl, (url: string) => getRequest<{ items: TApi[] }>(url).then((res) => res.data.items));
}

export function registerApi(body: TRegisterApi) {
  return postRequest<TRegisterApi, TApi>(apisUrl, body);
}
