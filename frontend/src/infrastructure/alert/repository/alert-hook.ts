import { Alert } from "@/domain/alert/entity";
import { IAlertRepository } from "@/domain/alert/repository";
import { Reducer, useMemo, useReducer } from "react";

type State = {
  alerts: Alert[];
};

type Action =
  | {
      type: "add";
      payload: {
        alert: Alert;
      };
    }
  | {
      type: "remove";
      payload: {
        id: string;
      };
    }
  | {
      type: "clear";
    }
  | {
      type: "next";
    };

const reducer: Reducer<State, Action> = (state, action) => {
  switch (action.type) {
    case "add": {
      const existingAlert = state.alerts.find(
        (alert) => alert.id === action.payload.alert.id
      );

      if (existingAlert) {
        return state;
      }

      return {
        alerts: [...state.alerts, action.payload.alert],
      };
    }
    case "remove": {
      return {
        alerts: state.alerts.filter((alert) => alert.id !== action.payload.id),
      };
    }
    case "clear": {
      return {
        alerts: [],
      };
    }
    case "next": {
      return {
        alerts: state.alerts.slice(1),
      };
    }
  }
};

export type AlertState = {
  alerts: Alert[];
  topAlert: Alert | null;
  length: number;
  hasAlert: boolean;
};

export function useAlertReducer(): {
  state: AlertState;
  action: IAlertRepository;
} {
  const [state, dispatch] = useReducer(reducer, {
    alerts: [],
  });

  const alertState: AlertState = useMemo(
    () => ({
      alerts: state.alerts,
      topAlert: state.alerts.length > 0 ? state.alerts[0] : null,
      length: state.alerts.length,
      hasAlert: state.alerts.length > 0,
    }),
    [state]
  );

  const action: IAlertRepository = useMemo(
    () => ({
      save: (alert: Alert) => {
        dispatch({
          type: "add",
          payload: { alert },
        });
      },
      remove: (alertId: string) => {
        dispatch({
          type: "remove",
          payload: { id: alertId },
        });
      },
      next: () => {
        dispatch({
          type: "next",
        });
      },
      clear: () => {
        dispatch({
          type: "clear",
        });
      },
    }),
    []
  );

  return {
    state: alertState,
    action,
  };
}
