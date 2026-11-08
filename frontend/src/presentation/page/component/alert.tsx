import {
  useAlert,
  useAlertRepository,
} from "@/infrastructure/alert/repository";
import { useEffect } from "react";

export function P_Page_Alert() {
  const state = useAlert();
  const action = useAlertRepository();

  useEffect(() => {
    if (state.topAlert) {
      const alertInstance = state.topAlert;

      if (alertInstance.type === "confirm") {
        if (confirm(alertInstance.message)) {
          alertInstance.onConfirm && alertInstance.onConfirm();
        } else {
          alertInstance.onCancel && alertInstance.onCancel();
        }
      } else {
        alert(alertInstance.message);
      }

      action.next();
    }
  }, [state, action]);

  return <></>;
}
