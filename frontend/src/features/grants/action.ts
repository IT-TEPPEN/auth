import { useState } from "react";
import { describeApiError } from "@/features/common/api-error";

// Runs one change of the grants, then reloads them. A refusal stays as a message.
export function useGrantAction(reload: () => Promise<unknown>) {
  const [error, setError] = useState("");
  const [sending, setSending] = useState(false);

  const run = async (change: () => Promise<unknown>): Promise<boolean> => {
    setError("");
    setSending(true);
    try {
      await change();
      return true;
    } catch (err) {
      setError(describeApiError(err).message);
      return false;
    } finally {
      await reload();
      setSending(false);
    }
  };
  return { run, error, sending };
}
