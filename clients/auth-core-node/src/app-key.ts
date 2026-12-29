import { createPrivateKey, createPublicKey, generateKeyPairSync, type KeyObject } from "node:crypto";
import { calculateJwkThumbprint, SignJWT } from "jose";

type PublicJwk = Readonly<{ kty: "EC"; crv: "P-256"; x: string; y: string }>;

/** The key the app proves itself with to the auth app (ES256). */
export class AppKey {
  readonly #privateKey: KeyObject;

  private constructor(privateKey: KeyObject) {
    this.#privateKey = privateKey;
  }

  static generate(): AppKey {
    return new AppKey(generateKeyPairSync("ec", { namedCurve: "P-256" }).privateKey);
  }

  static fromPem(pem: string): AppKey {
    const key = createPrivateKey(pem);
    if (key.asymmetricKeyDetails?.namedCurve !== "prime256v1") throw new Error("not a key of ES256");
    return new AppKey(key);
  }

  toPem(): string {
    return this.#privateKey.export({ type: "pkcs8", format: "pem" }) as string;
  }

  publicJwk(): PublicJwk {
    const { x, y } = createPublicKey(this.#privateKey).export({ format: "jwk" });
    return { kty: "EC", crv: "P-256", x: x!, y: y! };
  }

  /** RFC 7638, as the auth app's screens show it. */
  thumbprint(): Promise<string> {
    return calculateJwkThumbprint(this.publicJwk());
  }

  /** RFC 7523, with the public key in the header for a key the auth app does not know yet. */
  assertion(appId: string, subject: string, issuerUrl: string): Promise<string> {
    return new SignJWT()
      .setProtectedHeader({ alg: "ES256", jwk: this.publicJwk() })
      .setIssuer(appId)
      .setSubject(subject)
      .setAudience(issuerUrl)
      .setIssuedAt()
      .setExpirationTime("60s")
      .sign(this.#privateKey);
  }
}
