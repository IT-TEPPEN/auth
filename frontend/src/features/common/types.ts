import { AxiosError } from "axios";

export type AxiosErrorResponse = AxiosError<{ detail: string }>;

export type TOptions = {
  value: string;
  label: string;
};
