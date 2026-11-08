import axios from "axios";
import useSWR from "swr";
import { TRequestAddSite } from "./types/request-types";

type TSite = {
  id: number;
  url: string;
};

export function useSWRSites() {
  return useSWR("/api/sites", (url) =>
    axios.get<TSite[]>(url).then((res) => res.data)
  );
}

export function useLogicAddSite() {
  const { mutate } = useSWRSites();

  const addSite = (request: TRequestAddSite) =>
    axios.post("/api/sites", { url: request.url }).then((res) => {
      mutate();
      return res;
    });

  return { addSite };
}

export function useLogicDeleteSite() {
  const { mutate } = useSWRSites();

  const deleteSite = (siteId: number) =>
    axios.delete<null>(`/api/sites/${siteId}`).then((res) => {
      mutate();
      return res.data;
    });

  return { deleteSite };
}
