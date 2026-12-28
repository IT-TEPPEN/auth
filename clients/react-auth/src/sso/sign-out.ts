import axios from "axios";
import { useCallback } from "react";
import { goTo } from "./navigation";

export function useSignOut() {
  return {
    /** Signs out of this app and the auth app, and goes to the top of this app. */
    signOut: useCallback(async (): Promise<void> => {
      const res = await axios.post<{ next_url: string }>("/auth/sign-out");
      goTo(res.data.next_url);
    }, []),
  };
}
