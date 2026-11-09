export type ResponseErrorType =
  | "NotSignedIn"
  | "NotAllowed"
  | "ValidationError"
  | "Other";

export type ResponseResult<ResponseData> =
  | {
      isError: false;
      data: ResponseData;
    }
  | {
      isError: true;
      type: ResponseErrorType;
      message: string;
    };
