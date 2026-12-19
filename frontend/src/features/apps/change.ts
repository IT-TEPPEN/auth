import { useState } from "react";
import { AxiosResponse } from "axios";
import { describeApiError } from "@/features/common/api-error";
import { useRefreshApps, useSWRApp } from "./requests";
import { TApp } from "./types";

// Runs one change of an app and shows the app after it. A refusal stays as a message unless
// shownElsewhere takes it (input errors under their inputs).
export function useAppChange(appId: string) {
  const { mutate } = useSWRApp(appId);
  const refreshApps = useRefreshApps();
  const [error, setError] = useState("");
  const [sending, setSending] = useState(false);

  const run = async (change: () => Promise<AxiosResponse<TApp>>, shownElsewhere?: (err: unknown) => boolean): Promise<boolean> => {
    setError("");
    setSending(true);
    try {
      const { data } = await change();
      await mutate(data, { revalidate: false });
      refreshApps();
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
