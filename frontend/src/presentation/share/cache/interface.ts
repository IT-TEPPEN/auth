import { ResponseErrorType } from "@/domain/share/type";

export type ICache<CacheData> =
  | {
      isLoading: true;
      mutate: (data?: CacheData) => Promise<CacheData | undefined>;
    }
  | ({
      isLoading: false;
      isValidating: boolean;
      mutate: (data?: CacheData) => Promise<CacheData | undefined>;
    } & (
      | {
          isError: true;
          errorType: ResponseErrorType;
          message: string;
        }
      | {
          isError: false;
          data: CacheData;
        }
    ));
