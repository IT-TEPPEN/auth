import useSWR from "swr";
import { deleteRequest, getRequest, postRequest } from "../common/requests";
import { TAppRegistration, TApprovalRequest, TNewApprovalRequest } from "./types";

const registrationsUrl = "/api/v3/app-registrations";
const registrationUrl = (userCode: string) => `${registrationsUrl}/${encodeURIComponent(userCode)}`;

export function useSWRApprovalRequests() {
  return useSWR<TApprovalRequest[]>(registrationsUrl, (url: string) =>
    getRequest<{ items: TApprovalRequest[] }>(url).then((res) => res.data.items),
  );
}

// Loads nothing until there is a code to look up.
export function useSWRAppRegistration(userCode: string) {
  return useSWR<TAppRegistration>(userCode ? registrationUrl(userCode) : null, (url: string) =>
    getRequest<TAppRegistration>(url).then((res) => res.data),
  );
}

// Takes the place of the app's request still waiting, if any.
export function requestAppApproval(userCode: string, body: TNewApprovalRequest) {
  return postRequest<TNewApprovalRequest, TAppRegistration>(`${registrationUrl(userCode)}/request`, body);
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
