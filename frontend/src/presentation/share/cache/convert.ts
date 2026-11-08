import { SWRResponse } from "swr";
import { ICache } from "./interface";
import { ResponseErrorType } from "@/domain/share/type";

interface IError {
  isError: true;
  type: ResponseErrorType;
  message: string;
}

export function convertSWRResponseToCache<T>(
  response: SWRResponse<T, IError>
): ICache<T> {
  const { data, error, isValidating, isLoading, mutate } = response;

  if (isLoading) {
    return {
      isLoading: true,
      mutate,
    };
  }

  if (error) {
    return {
      isLoading: false,
      isValidating,
      mutate,
      isError: error.isError,
      errorType: error.type,
      message: error.message,
    };
  }

  if (!data) {
    return {
      isLoading: false,
      isValidating,
      mutate,
      isError: true,
      errorType: "Other",
      message: "No data found",
    };
  }

  return {
    isLoading: false,
    isValidating,
    mutate,
    isError: false,
    data: data,
  };
}
