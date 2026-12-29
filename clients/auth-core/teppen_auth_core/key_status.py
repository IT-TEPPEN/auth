from enum import Enum

from .app_key import AppKey
from .exceptions import AuthenticationServerException
from .oauth2 import post_form


class KeyStatus(Enum):
    """What the auth app says about a key (its ADR-026 §8)."""

    APPROVED = "approved"
    REQUESTED = "requested"
    REJECTED = "rejected"
    EXPIRED = "expired"
    UNKNOWN = "unknown"  # not requested, or no longer approved


def get_key_status(key: AppKey, app_id: str, issuer_url: str, backchannel_url: str) -> KeyStatus:
    answer = post_form(
        f"{backchannel_url}/oauth2/key-status",
        {
            "client_id": app_id,
            "client_assertion_type": "urn:ietf:params:oauth:client-assertion-type:jwt-bearer",
            "client_assertion": key.assertion(app_id, app_id, issuer_url),
        },
    )
    try:
        return KeyStatus(answer["status"])
    except (KeyError, TypeError, ValueError) as e:
        raise AuthenticationServerException("Authentication server error: not a key status") from e
