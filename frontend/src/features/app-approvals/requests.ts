import useSWR from "swr";
import { deleteRequest, getRequest, postRequest } from "../common/requests";
import { TAppRegistration } from "./types";

const registrationUrl = (userCode: string) => `/api/v3/app-registrations/${encodeURIComponent(userCode)}`;

// Loads nothing until there is a code to look up.
export function useSWRAppRegistration(userCode: string) {
  return useSWR<TAppRegistration>(userCode ? registrationUrl(userCode) : null, (url: string) =>
    getRequest<TAppRegistration>(url).then((res) => res.data),
  );
}

// Approving replaces the key of an app approved before.
export function approveAppRegistration(userCode: string) {
  return postRequest<undefined, TAppRegistration>(`${registrationUrl(userCode)}/approve`);
}

export function rejectAppRegistration(userCode: string) {
  return postRequest<undefined, TAppRegistration>(`${registrationUrl(userCode)}/reject`);
}

// Removes the key too; the app asks again to be approved.
export function withdrawAppApproval(appId: string) {
  return deleteRequest(`/api/v3/apps/${encodeURIComponent(appId)}/approval`);
}
