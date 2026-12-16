import { useState } from "react";
import { AxiosResponse } from "axios";
import { describeApiError } from "@/features/common/api-error";
import { useRefreshGroups, useSWRGroup } from "./requests";
import { TGroup } from "./types";

// Runs one change of a group and shows the group after it; a refusal stays as a message.
export function useGroupChange(groupId: string) {
  const { mutate } = useSWRGroup(groupId);
  const refreshGroups = useRefreshGroups();
  const [error, setError] = useState("");
  const [sending, setSending] = useState(false);

  const run = async (change: () => Promise<AxiosResponse<TGroup>>): Promise<boolean> => {
    setError("");
    setSending(true);
    try {
      const { data } = await change();
      await mutate(data, { revalidate: false });
      refreshGroups();
      return true;
    } catch (err) {
      setError(describeApiError(err).message);
      return false;
    } finally {
      setSending(false);
    }
  };
  return { run, error, sending };
}
