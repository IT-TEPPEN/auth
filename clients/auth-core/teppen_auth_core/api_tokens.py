import threading
import time
from typing import Callable, Dict, Tuple

from .other_api import OtherApi

# The access token of a session is replaced as often, so what the person or the API's owner took back
# stops here as soon as the sign-in would.
_KEPT_SECONDS = 300
_RENEW_BEFORE_SECONDS = 60


class ApiTokens:
    """The tokens this process holds for the APIs of other apps, each traded for the access token of a
    session, or for the one a caller of this app came with."""

    def __init__(self, trade: Callable[[str, OtherApi], Tuple[str, float]]):
        """trade returns the token for the API, and the seconds it lasts."""
        self._trade = trade
        self._lock = threading.Lock()
        # (access token, API) to (its token, until when of time.monotonic)
        self._kept: Dict[Tuple[str, OtherApi], Tuple[str, float]] = {}

    def get(self, access_token: str, api: OtherApi) -> str:
        asked_at = time.monotonic()
        with self._lock:
            token, until = self._kept.get((access_token, api), ("", 0.0))
        if asked_at < until:
            return token
        # Not under the lock: the other people need not wait. Two tokens for one API do no harm.
        token, expires_in = self._trade(access_token, api)
        with self._lock:
            self._kept = {key: kept for key, kept in self._kept.items() if asked_at < kept[1]}
            self._kept[access_token, api] = token, asked_at + min(_KEPT_SECONDS, expires_in - _RENEW_BEFORE_SECONDS)
        return token
