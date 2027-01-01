import { useState } from "react";
import { AxiosResponse } from "axios";
import { describeApiError } from "@/features/common/api-error";
import { useRefreshSecrets, useSWRSecret } from "./requests";
import { TSecret } from "./types";

// Runs one change of an item and shows the item after it; a refusal stays as a message.
export function useSecretChange(id: string) {
  const { mutate } = useSWRSecret(id);
  const refreshSecrets = useRefreshSecrets();
  const [error, setError] = useState("");
  const [sending, setSending] = useState(false);

  const run = async (change: () => Promise<AxiosResponse<TSecret>>): Promise<boolean> => {
    setError("");
    setSending(true);
    try {
      const { data } = await change();
      await mutate(data, { revalidate: false });
      refreshSecrets();
      return true;
    } catch (err) {
      setError(describeApiError(err, { withFields: true }).message);
      // A rotation that fails leaves its mark in the item.
      refreshSecrets();
      return false;
    } finally {
      setSending(false);
    }
  };
  return { run, error, sending };
}
