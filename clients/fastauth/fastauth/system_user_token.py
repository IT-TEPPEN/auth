import threading
import time
from typing import Optional

from .app_key import AppKey
from .exceptions import AppNotApprovedException, AuthenticationServerException, RefusedByAuthAppException
from .oauth2 import post_form
from .registered_app import RegisteredApp

_RENEW_BEFORE_SECONDS = 60


class SystemUserToken:
    """The app's token for the auth app's own API, as one of its system users (the auth app's ADR-026 §8)."""

    def __init__(self, app: RegisteredApp, system_user_id: str):
        self._app = app
        self._system_user_id = system_user_id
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
        key = self._app.keys.find().approved
        refused: Optional[RefusedByAuthAppException] = None
        if key is not None:
            try:
                self._request(key)
                return
            except RefusedByAuthAppException as e:
                if e.error != "invalid_grant":
                    raise
                refused = e
        # Perhaps the next key has been approved since.
        approval = self._app.approval()
        self._app.keep(approval)
        now = approval.approved()
        if now is None:
            raise AppNotApprovedException(
                f"アプリ {self._app.app_id} は、認証アプリで承認されていません。{self._app.issuer_url}/apps/{self._app.app_id} で申し込んでください。"
            )
        if key is not None and refused is not None and now.thumbprint() == key.thumbprint():
            raise refused  # not about the key
        self._request(now)

    def _request(self, key: AppKey) -> None:
        issuer_url = self._app.issuer_url
        requested_at = time.monotonic()
        answer = post_form(
            "token",
            {
                "grant_type": "urn:ietf:params:oauth:grant-type:jwt-bearer",
                "assertion": key.assertion(self._app.app_id, self._system_user_id, issuer_url),
                "resource": f"{issuer_url}/api",
            },
        )
        try:
            self._token, self._renew_at = (
                str(answer["access_token"]),
                requested_at + float(answer["expires_in"]) - _RENEW_BEFORE_SECONDS,
            )
        except (KeyError, TypeError, ValueError) as e:
            raise AuthenticationServerException("Authentication server error: not a token") from e
