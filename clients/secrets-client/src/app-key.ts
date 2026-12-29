import { createPrivateKey, sign, type KeyObject } from "node:crypto";

const ASSERTION_LIFETIME_SECONDS = 60;

const encode = (part: object) => Buffer.from(JSON.stringify(part)).toString("base64url");

/** The key by which the auth app knows the app, once an administrator approved it. */
export class AppKey {
  readonly #key: KeyObject;

  /** @param pem an EC P-256 private key */
  constructor(pem: string) {
    const key = createPrivateKey(pem);
    if (key.asymmetricKeyType !== "ec" || key.asymmetricKeyDetails?.namedCurve !== "prime256v1") {
      throw new TypeError("アプリの鍵は、EC P-256 の秘密鍵にしてください。");
    }
    this.#key = key;
  }

  /** An assertion that asks the auth app for a token as subject (RFC 7523). */
  assertion(appId: string, subject: string, issuerUrl: string): string {
    const now = Math.floor(Date.now() / 1000);
    const signed = `${encode({ alg: "ES256", typ: "JWT" })}.${encode({
      iss: appId,
      sub: subject,
      aud: issuerUrl,
      iat: now,
      exp: now + ASSERTION_LIFETIME_SECONDS,
    })}`;
    const signature = sign("sha256", Buffer.from(signed), { key: this.#key, dsaEncoding: "ieee-p1363" });
    return `${signed}.${signature.toString("base64url")}`;
  }
}
