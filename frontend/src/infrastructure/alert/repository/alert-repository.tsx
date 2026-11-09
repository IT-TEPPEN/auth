import { IAlertRepository } from "@/domain/alert/repository";
import { createContext, useContext } from "react";
import { AlertState, useAlertReducer } from "./alert-hook";

const AlertStateContext = createContext<AlertState | null>(null);
const AlertActionContext = createContext<IAlertRepository | null>(null);

export function AlertProvider(props: { children: React.ReactNode }) {
  const { state, action } = useAlertReducer();

  return (
    <AlertStateContext.Provider value={state}>
      <AlertActionContext.Provider value={action}>
        {props.children}
      </AlertActionContext.Provider>
    </AlertStateContext.Provider>
  );
}

export function useAlertRepository(): IAlertRepository {
  const context = useContext(AlertActionContext);

  if (!context) {
    throw new Error("useAlertRepository must be used within an AlertProvider");
  }

  return context;
}

export function useAlert(): AlertState {
  const context = useContext(AlertStateContext);

  if (!context) {
    throw new Error("useAlert must be used within an AlertProvider");
  }

  return context;
}
