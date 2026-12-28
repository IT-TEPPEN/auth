// What the tests that do not simply pass are expected to end with, by test module. Any other result,
// a warning not named here, or a named one that no longer comes fails the run.
export type Expected =
  | { result: "WARNING"; warnings: string[]; because: string }
  | { result: "SKIPPED"; because: string }
  // The suite leaves a screenshot to a person's judgement; the screen it must show is checked here.
  | { result: "REVIEW"; screen: "sign-in" | "error" };

export const expected: Record<string, Expected> = {
  "oidcc-scope-profile": {
    result: "WARNING",
    warnings: ["VerifyScopesReturnedInUserInfoClaims"],
    because: "Accounts hold no optional profile claims, such as nickname and birthdate.",
  },
  "oidcc-scope-email": {
    result: "WARNING",
    warnings: ["EnsureIdTokenDoesNotContainEmailForScopeEmail"],
    because: "The ID token carries the email address (ADR-028 §2).",
  },
  "oidcc-alternate-happy-flow": {
    result: "WARNING",
    warnings: ["EnsureIdTokenDoesNotContainEmailForScopeEmail"],
    because: "The ID token carries the email address (ADR-028 §2).",
  },
  "oidcc-ensure-request-with-acr-values-succeeds": {
    result: "WARNING",
    warnings: ["ValidateIdTokenACRClaimAgainstAcrValuesRequest"],
    because: "There is one way to sign in, so no acr is told (ADR-010).",
  },
  "oidcc-codereuse-30seconds": {
    result: "WARNING",
    warnings: ["EnsureHttpStatusCodeIs4xx"],
    because: "A code used twice is refused, but what its first use gave stays valid (ADR-010 §2).",
  },
  "oidcc-claims-essential": {
    result: "WARNING",
    warnings: ["EnsureUserInfoContainsName"],
    because: "The claims parameter, which is optional, is not supported; apps ask for the profile scope.",
  },
  "oidcc-scope-address": { result: "SKIPPED", because: "There is no address scope." },
  "oidcc-scope-phone": { result: "SKIPPED", because: "There is no phone scope." },
  "oidcc-scope-all": { result: "SKIPPED", because: "There are no address and phone scopes." },
  "oidcc-unsigned-request-object-supported-correctly-or-rejected-as-unsupported": {
    result: "SKIPPED",
    because: "Request objects are refused with request_not_supported.",
  },
  "oidcc-prompt-login": { result: "REVIEW", screen: "sign-in" },
  "oidcc-max-age-1": { result: "REVIEW", screen: "sign-in" },
  "oidcc-ensure-registered-redirect-uri": { result: "REVIEW", screen: "error" },
  "oidcc-ensure-request-object-with-redirect-uri": { result: "REVIEW", screen: "error" },
};
