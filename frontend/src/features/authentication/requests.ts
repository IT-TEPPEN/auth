import {
  TResponseAuthentication,
  TResponseSignUp,
} from "./types/response-types";
import {
  deleteRequest,
  getRequest,
  patchRequest,
  postRequest,
} from "../common/requests";
import {
  TRequestPatchPassword,
  TRequestPostSendMail,
  TRequestPostSignIn,
  TRequestPostSignUp,
  TRequestResetPassword,
  TRequestValidateCode,
  TRequestValidateEmail,
} from "./types/request-types";

export function reqGetSignIn() {
  return getRequest<TResponseAuthentication>(`/api/auth/sign-in`);
}

export function reqGetValidateCode(params: TRequestValidateCode) {
  return getRequest<null>(`/api/auth/validate-code`, { params });
}

export function reqPostSignUp(data: TRequestPostSignUp) {
  return postRequest<TRequestPostSignUp, TResponseSignUp>(
    `/api/auth/sign-up`,
    data
  );
}

export function reqPostSignIn(data: TRequestPostSignIn) {
  return postRequest<TRequestPostSignIn, null>(`/api/auth/sign-in`, data);
}

export function reqPostValidateCode() {
  return postRequest<undefined, null>(`/api/auth/validate-code`);
}
export function reqPostValidateEmail(data: TRequestValidateEmail) {
  return postRequest<TRequestValidateEmail, null>(
    `/api/auth/validate-email`,
    data
  );
}

export function reqPostResetPassword(data: TRequestResetPassword) {
  return postRequest<TRequestResetPassword, null>(
    `/api/auth/reset-password`,
    data
  );
}

export function reqPatchPassword(data: TRequestPatchPassword) {
  return patchRequest<TRequestPatchPassword, null>(`/api/auth/password`, data);
}

export function reqPostRefreshToken() {
  return postRequest<undefined, TResponseAuthentication>(`/api/auth/refresh`);
}

export function reqPostSendMailForResetPassword(data: TRequestPostSendMail) {
  return postRequest<TRequestPostSendMail, null>(
    `/api/auth/reset-password-send-url`,
    data
  );
}

export function reqDeleteSignIn() {
  return deleteRequest<null>(`/api/auth/sign-in`);
}
