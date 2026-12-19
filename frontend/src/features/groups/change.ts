import { useState } from "react";
import { AxiosResponse } from "axios";
import { describeApiError } from "@/features/common/api-error";
import { useRefreshGroups, useSWRGroup } from "./requests";
import { TGroup } from "./types";

// Runs one change of a group and shows the group after it. A refusal stays as a message unless
// shownElsewhere takes it (input errors under their inputs).
export function useGroupChange(groupId: string) {
  const { mutate } = useSWRGroup(groupId);
  const refreshGroups = useRefreshGroups();
  const [error, setError] = useState("");
  const [sending, setSending] = useState(false);

  const run = async (change: () => Promise<AxiosResponse<TGroup>>, shownElsewhere?: (err: unknown) => boolean): Promise<boolean> => {
    setError("");
    setSending(true);
    try {
      const { data } = await change();
      await mutate(data, { revalidate: false });
      refreshGroups();
      return true;
    } catch (err) {
      if (!shownElsewhere?.(err)) setError(describeApiError(err).message);
      return false;
    } finally {
      setSending(false);
    }
  };
  return { run, error, sending };
}
