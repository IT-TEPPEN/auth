import base64
import hashlib
import json
import time
from typing import Dict

import jwt
from cryptography.hazmat.primitives import serialization
from cryptography.hazmat.primitives.asymmetric import ec


def _base64url(data: bytes) -> str:
    return base64.urlsafe_b64encode(data).rstrip(b"=").decode()


class AppKey:
    """The key the app proves itself with to the auth app (ES256)."""

    def __init__(self, private_key: ec.EllipticCurvePrivateKey):
        self._private_key = private_key

    @classmethod
    def generate(cls) -> "AppKey":
        return cls(ec.generate_private_key(ec.SECP256R1()))

    @classmethod
    def from_pem(cls, pem: str) -> "AppKey":
        key = serialization.load_pem_private_key(pem.encode(), password=None)
        if not isinstance(key, ec.EllipticCurvePrivateKey):
            raise ValueError("アプリの鍵が ES256 の鍵ではありません。")
        return cls(key)

    def to_pem(self) -> str:
        return self._private_key.private_bytes(
            serialization.Encoding.PEM,
            serialization.PrivateFormat.PKCS8,
            serialization.NoEncryption(),
        ).decode()

    def public_jwk(self) -> Dict[str, str]:
        # Not PyJWT's to_jwk: some versions drop the leading zeros RFC 7518 §6.2.1.2 asks for.
        numbers = self._private_key.public_key().public_numbers()
        return {
            "crv": "P-256",
            "kty": "EC",
            "x": _base64url(numbers.x.to_bytes(32, "big")),
            "y": _base64url(numbers.y.to_bytes(32, "big")),
        }

    def thumbprint(self) -> str:
        """RFC 7638, as the auth app's screens show it."""
        canonical = json.dumps(self.public_jwk(), sort_keys=True, separators=(",", ":"))
        return _base64url(hashlib.sha256(canonical.encode()).digest())

    def assertion(self, app_id: str, subject: str, issuer_url: str) -> str:
        """RFC 7523, with the public key in the header for a key the auth app does not know yet."""
        now = int(time.time())
        return jwt.encode(
            {"iss": app_id, "sub": subject, "aud": issuer_url, "iat": now, "exp": now + 60},
            self._private_key,
            algorithm="ES256",
            headers={"jwk": self.public_jwk()},
        )
