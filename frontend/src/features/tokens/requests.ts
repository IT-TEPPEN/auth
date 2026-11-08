import { TResTokens } from "./types";
import {
  TRequestOptions,
  deleteRequest,
  getRequest,
  postRequest,
  useSWRGetRequest,
} from "../common/requests";
import { TResponseSession } from "./types/response-types";
import { useSWRConfig } from "swr";

type TRequestPostToken = {
  usecase: string;
};

export function reqGetMyTokens() {
  return getRequest<TResponseSession[]>(`/api/tokens/my`);
}

export function useSWRMyTokens(options?: TRequestOptions<TResponseSession[]>) {
  return useSWRGetRequest<TResponseSession[]>(`/api/tokens/my`, options);
}

export function reqPostToken(data: TRequestPostToken) {
  return postRequest<TRequestPostToken, TResTokens>(`/api/tokens`, data);
}

export function reqDeleteMyToken(keyId: string) {
  return deleteRequest<null>(`/api/tokens/my/key/${keyId}`);
}

export function useMutateMyTokens() {
  const { mutate } = useSWRConfig();

  return {
    mutateMyToken: () => {
      mutate(`/api/tokens/my`);
    },
  };
}
