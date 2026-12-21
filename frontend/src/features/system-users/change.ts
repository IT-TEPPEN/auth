import { useState } from "react";
import { describeApiError } from "@/features/common/api-error";
import { useRefreshSystemUsers } from "./requests";

// Runs one change of a system user and reads the lists again. A refusal stays as a message unless
// shownElsewhere takes it (input errors under their inputs).
export function useSystemUserChange() {
  const refresh = useRefreshSystemUsers();
  const [error, setError] = useState("");
  const [sending, setSending] = useState(false);

  const run = async (change: () => Promise<unknown>, shownElsewhere?: (err: unknown) => boolean): Promise<boolean> => {
    setError("");
    setSending(true);
    try {
      await change();
      await refresh();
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
