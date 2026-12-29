import threading
import time
from typing import Dict, Optional, Tuple

from .registered_app import RegisteredApp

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


class SystemUserTokens:
    """The tokens this process holds as the system users of the app. Only for an approved app."""

    def __init__(self, app: RegisteredApp):
        self._app = app
        self._lock = threading.Lock()
        self._tokens: Dict[Tuple[str, str], SystemUserToken] = {}

    def of(self, system_user_id: str, api_identifier: str) -> SystemUserToken:
        with self._lock:
            key = system_user_id, api_identifier
            if key not in self._tokens:
                self._tokens[key] = SystemUserToken(self._app, system_user_id, api_identifier)
            return self._tokens[key]
