import threading
import time
from functools import lru_cache
from typing import Dict, Optional

import jwt
import requests

from .env import AUTH_APP_HOST, AUTH_APP_PROTOCOL
from .exceptions import AuthenticationServerException
from .trace import trace_headers

_USE_FOR_SECONDS = 3600  # the auth app's Cache-Control
_ASK_AGAIN_AFTER_SECONDS = 60  # a token can name any key, so an unknown one must not ask each time
_RETRY_AFTER_SECONDS = 5


class IssuerKeys:
    """The keys the auth app signs standard tokens with (its ADR-021)."""

    def __init__(self, url: str):
        self._url = url
        self._lock = threading.Lock()
        self._keys: Dict[str, jwt.PyJWK] = {}
        # Of time.monotonic.
        self._expire_at = float("-inf")
        self._ask_again_at = float("-inf")

    def find(self, key_id: str) -> Optional[jwt.PyJWK]:
        """Raises AuthenticationServerException if there are no keys to check with."""
        with self._lock:
            now = time.monotonic()
            expired = now >= self._expire_at
            if (expired or key_id not in self._keys) and now >= self._ask_again_at:
                self._ask_again_at = now + _RETRY_AFTER_SECONDS
                try:
                    self._keys = self._fetch()
                except AuthenticationServerException:
                    if expired:
                        raise
                else:
                    self._expire_at, self._ask_again_at = now + _USE_FOR_SECONDS, now + _ASK_AGAIN_AFTER_SECONDS
            elif expired:
                raise AuthenticationServerException("no keys of the auth app")
            return self._keys.get(key_id)

    def _fetch(self) -> Dict[str, jwt.PyJWK]:
        try:
            res = requests.get(self._url, headers=trace_headers(), timeout=5, allow_redirects=False)
            if res.status_code != 200:
                raise AuthenticationServerException(f"Authentication server error: {res.status_code}")
            return {key.key_id: key for key in jwt.PyJWKSet.from_dict(res.json()).keys if key.key_id}
        except (requests.RequestException, jwt.PyJWTError, AttributeError, TypeError) as e:
            raise AuthenticationServerException("Authentication server error: no keys") from e


@lru_cache(maxsize=None)
def issuer_keys() -> IssuerKeys:
    return IssuerKeys(f"{AUTH_APP_PROTOCOL}://{AUTH_APP_HOST}/.well-known/jwks.json")
