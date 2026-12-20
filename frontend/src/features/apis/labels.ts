import { TGrantPolicy } from "./types";

export const grantPolicyLabel: Record<TGrantPolicy, string> = {
  after_approval: "許してから使う",
  on_request: "申し込むと許す",
  on_request_by_approved_app: "承認したアプリには申し込むと許す",
};
