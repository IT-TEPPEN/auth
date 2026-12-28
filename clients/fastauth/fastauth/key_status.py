from enum import Enum

import requests

from .app_key import AppKey
from .env import AUTH_APP_HOST, AUTH_APP_PROTOCOL
from .exceptions import AuthenticationServerException, RefusedByAuthAppException


class KeyStatus(Enum):
    """What the auth app says about a key (its ADR-026 §8)."""

    APPROVED = "approved"
    REQUESTED = "requested"
    REJECTED = "rejected"
    EXPIRED = "expired"
    UNKNOWN = "unknown"  # not requested, or no longer approved


def get_key_status(key: AppKey, app_id: str, issuer_url: str) -> KeyStatus:
    try:
        res = requests.post(
            f"{AUTH_APP_PROTOCOL}://{AUTH_APP_HOST}/oauth2/key-status",
            data={
                "client_id": app_id,
                "client_assertion_type": "urn:ietf:params:oauth:client-assertion-type:jwt-bearer",
                "client_assertion": key.client_assertion(app_id, issuer_url),
            },
            timeout=10,
            allow_redirects=False,
        )
        answer = res.json()
    except requests.RequestException as e:  # no answer, or not JSON
        raise AuthenticationServerException("Authentication server error") from e
    if res.status_code == 200:
        try:
            return KeyStatus(answer["status"])
        except (KeyError, TypeError, ValueError) as e:
            raise AuthenticationServerException("Authentication server error: not a key status") from e
    if res.status_code < 500 and "error" in answer:
        raise RefusedByAuthAppException(answer["error"], answer.get("error_description", ""))
    raise AuthenticationServerException(f"Authentication server error: {res.status_code}")
