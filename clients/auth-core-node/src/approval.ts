import type { AppKey } from "./app-key.js";
import type { AppKeys } from "./app-keys.js";
import { AuthAppError } from "./auth-app-error.js";
import { postForm } from "./oauth2.js";

const STATUSES = ["approved", "requested", "rejected", "expired", "unknown"] as const;

/**
 * What the auth app says about a key (its ADR-026 §8). unknown: not requested, or no longer approved.
 */
export type KeyStatus = (typeof STATUSES)[number];

/** The app's approval by an administrator of the auth app (its ADR-026 §8), as it is now. */
export class Approval {
  readonly keys: AppKeys;
  readonly approvedStatus: KeyStatus;
  readonly nextStatus: KeyStatus;

  private constructor(keys: AppKeys, approvedStatus: KeyStatus, nextStatus: KeyStatus) {
    this.keys = keys;
    this.approvedStatus = approvedStatus;
    this.nextStatus = nextStatus;
  }

  static async ask(keys: AppKeys, appId: string, issuerUrl: string): Promise<Approval> {
    const statusOf = (key: AppKey | null) => (key === null ? "unknown" : askStatus(key, appId, issuerUrl));
    return new Approval(keys, await statusOf(keys.approved), await statusOf(keys.next));
  }

  /** The next key, if it is approved and so takes the place of the approved one. */
  get newlyApproved(): AppKey | null {
    return this.nextStatus === "approved" ? this.keys.next : null;
  }

  /** The key the app can use now. */
  get approved(): AppKey | null {
    return this.newlyApproved ?? (this.approvedStatus === "approved" ? this.keys.approved : null);
  }
}

async function askStatus(key: AppKey, appId: string, issuerUrl: string): Promise<KeyStatus> {
  const { status } = await postForm(`${issuerUrl}/oauth2/key-status`, {
    client_id: appId,
    client_assertion_type: "urn:ietf:params:oauth:client-assertion-type:jwt-bearer",
    client_assertion: await key.assertion(appId, appId, issuerUrl),
  });
  const known = STATUSES.find((s) => s === status);
  if (known === undefined) throw new AuthAppError("the auth app gave no key status");
  return known;
}
