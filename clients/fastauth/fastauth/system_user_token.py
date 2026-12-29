import threading
import time
from functools import lru_cache
from typing import Optional

from teppen_auth_core import RegisteredApp

from .registered_app import registered_app

_RENEW_BEFORE_SECONDS = 60


class SystemUserToken:
    """The app's token for an API, as one of its system users (the auth app's ADR-026 §8)."""

    def __init__(self, app: RegisteredApp, system_user_id: str, api_identifier: str):
        self._app = app
        self._system_user_id = system_user_id
        self._api_identifier = api_identifier
        self._lock = threading.Lock()
        self._token: Optional[str] = None
        self._renew_at = 0.0  # of time.monotonic

    def get(self) -> str:
        with self._lock:
            if self._token is None or time.monotonic() >= self._renew_at:
                self._renew()
            assert self._token is not None
            return self._token

    def discard(self, token: str) -> None:
        """token was refused. Another thread may have got a new one since."""
        with self._lock:
            if self._token == token:
                self._token = None

    def _renew(self) -> None:
        self._token = None
        app = self._app
        requested_at = time.monotonic()
        token, expires_in = app.token(
            lambda key: {
                "grant_type": "urn:ietf:params:oauth:grant-type:jwt-bearer",
                "assertion": key.assertion(app.app_id, self._system_user_id, app.issuer_url),
                "resource": self._api_identifier,
            },
            key_refused="invalid_grant",
        )
        self._token, self._renew_at = token, requested_at + expires_in - _RENEW_BEFORE_SECONDS


@lru_cache(maxsize=None)
def system_user_token(system_user_id: str, api_identifier: str) -> SystemUserToken:
    return SystemUserToken(registered_app(), system_user_id, api_identifier)
