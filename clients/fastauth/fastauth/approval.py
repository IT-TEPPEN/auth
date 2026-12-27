import threading
import time
from typing import Dict, Optional

import requests
from pydantic import BaseModel, Field

from .app_key import AppKey
from .env import AUTH_APP_HOST, AUTH_APP_PROTOCOL
from .exceptions import AuthenticationServerException, RefusedByAuthAppException
from .key_store import KeyStore

_REGISTRATION_URL = f"{AUTH_APP_PROTOCOL}://{AUTH_APP_HOST}/oauth2/device_authorization"

# Why a registration ended without the approval, as the auth app says it (RFC 8628 §3.5).
# invalid_grant: another one took its place, or the auth app no longer has it.
ENDED = ("access_denied", "expired_token", "invalid_grant")


class Registration(BaseModel):
    """A new key sent to the auth app, waiting for an owner's request and an administrator's decision."""

    private_key: str = Field(repr=False)
    device_code: str = Field(repr=False)
    verification_url: str
    interval: int
    ask_after: float  # Unix time


class ApprovalState(BaseModel):
    app_id: str
    approved_key: Optional[str] = Field(default=None, repr=False)
    registration: Optional[Registration] = None
    failure: Optional[str] = None  # one of ENDED, of the last registration


class AppApproval:
    """The app's approval by an administrator of the auth app (its ADR-026 §8).

    The approved key stays in use until another is approved. What it knows is all in the key store,
    so that every process of the app goes on from the same place.
    """

    def __init__(self, app_id: str, issuer_url: str, key_store: KeyStore):
        self._app_id = app_id
        self._issuer_url = issuer_url
        self._key_store = key_store
        self._lock = threading.Lock()

    def state(self) -> ApprovalState:
        text = self._key_store.read()
        state = ApprovalState.model_validate_json(text) if text else None
        if state is None or state.app_id != self._app_id:
            return ApprovalState(app_id=self._app_id)
        return state

    def start(self) -> None:
        """Sends a new key, unless one is waiting: anyone may start one, and must not end another's."""
        with self._lock:
            state = self.state()
            if state.registration is not None:
                return
            key = AppKey.generate()
            answer = self._post(_REGISTRATION_URL, key, {})
            state.failure = None
            state.registration = Registration(
                private_key=key.to_pem(),
                device_code=answer["device_code"],
                verification_url=answer["verification_uri_complete"],
                interval=answer.get("interval", 5),
                ask_after=0,
            )
            self._save(state)

    def refresh(self) -> None:
        """Asks the auth app for the decision, if a registration is waiting and it is time to ask."""
        with self._lock:
            state = self.state()
            asked = state.registration
            if asked is None or time.time() < asked.ask_after:
                return
            # Kept before asking: asking too soon, from any process, only puts the answer off (slow_down).
            asked.ask_after = time.time() + asked.interval + 1
            self._save(state)

        failure: Optional[str] = None
        try:
            self._post(
                f"{_REGISTRATION_URL}/status",
                AppKey.from_pem(asked.private_key),
                {"device_code": asked.device_code},
            )
        except RefusedByAuthAppException as e:
            if e.error in ("authorization_pending", "slow_down"):
                return
            if e.error not in ENDED:
                raise
            failure = e.error

        with self._lock:
            state = self.state()
            if state.registration is None or state.registration.device_code != asked.device_code:
                return  # another process has the answer already
            state.registration = None
            state.failure = failure
            if failure is None:
                state.approved_key = asked.private_key
            self._save(state)

    def _save(self, state: ApprovalState) -> None:
        self._key_store.write(state.model_dump_json())

    def _post(self, url: str, key: AppKey, form: Dict[str, str]) -> dict:
        try:
            res = requests.post(
                url,
                data={
                    "client_id": self._app_id,
                    "client_assertion_type": "urn:ietf:params:oauth:client-assertion-type:jwt-bearer",
                    "client_assertion": key.client_assertion(self._app_id, self._issuer_url),
                    **form,
                },
                timeout=10,
                allow_redirects=False,
            )
            answer = res.json()
        except requests.RequestException as e:  # no answer, or not JSON
            raise AuthenticationServerException("Authentication server error") from e
        if res.status_code == 200:
            return answer
        if res.status_code < 500 and "error" in answer:
            raise RefusedByAuthAppException(answer["error"], answer.get("error_description", ""))
        raise AuthenticationServerException(f"Authentication server error: {res.status_code}")
