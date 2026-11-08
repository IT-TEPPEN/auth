import { Alert } from "../entity";

export interface IAlertRepository {
  save: (alert: Alert) => void;
  remove: (alertId: string) => void;
  next: () => void;
  clear: () => void;
}
