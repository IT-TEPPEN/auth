import useSWR from "swr";
import { TApp } from "@/features/apps/types";
import { deleteRequest, getRequest, postRequest } from "../common/requests";
import { TNewApprovalRequest, TRequestingApp } from "./types";

const requestsOfAppUrl = (appId: string) => `/api/v3/apps/${encodeURIComponent(appId)}/approval-requests`;
const requestUrl = (app: TRequestingApp) => `${requestsOfAppUrl(app.id)}/${encodeURIComponent(app.approval_request.id)}`;

export function useSWRApprovalRequests() {
  return useSWR<TRequestingApp[]>("/api/v3/approval-requests", (url: string) =>
    getRequest<{ items: TRequestingApp[] }>(url).then((res) => res.data.items),
  );
}

// Takes the place of the app's last request, if any.
export function requestAppApproval(appId: string, body: TNewApprovalRequest) {
  return postRequest<TNewApprovalRequest, TApp>(requestsOfAppUrl(appId), body);
}

// Approving replaces the key of an app approved before. The API refuses to decide on a request that
// another took the place of since the screen showed it.
export function approveApp(app: TRequestingApp) {
  return postRequest<undefined, TApp>(`${requestUrl(app)}/approve`);
}

export function rejectApproval(app: TRequestingApp) {
  return postRequest<undefined, TApp>(`${requestUrl(app)}/reject`);
}

// Removes the key too; an owner requests the approval again.
export function withdrawAppApproval(appId: string) {
  return deleteRequest(`/api/v3/apps/${encodeURIComponent(appId)}/approval`);
}
