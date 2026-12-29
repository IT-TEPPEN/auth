import json
import logging
import threading
from dataclasses import dataclass, replace
from typing import Optional

from .app_key import AppKey
from .key_store import KeyStore

_logger = logging.getLogger("teppen_auth")


@dataclass(frozen=True)
class AppKeys:
    approved: Optional[AppKey] = None
    # The key to be approved next; the approved one stays in use until then.
    next: Optional[AppKey] = None


class AppKeyRepository:
    """The app's keys in the key store, from which every process of the app goes on."""

    def __init__(self, app_id: str, key_store: KeyStore):
        self._app_id = app_id
        self._key_store = key_store
        self._lock = threading.Lock()

    def find(self) -> AppKeys:
        """Keys that cannot be read are no keys: the app goes on by having a new one approved."""
        text = self._key_store.read()
        if not text:
            return AppKeys()
        try:
            stored = json.loads(text)
            app_id = stored["app_id"]
            keys = AppKeys(approved=_key(stored["approved_key"]), next=_key(stored["next_key"]))
        except (ValueError, KeyError, TypeError, AttributeError) as e:
            # The kind only: the message could quote the secret.
            _logger.error("the app's keys in the key store cannot be read (%s)", type(e).__name__)
            return AppKeys()
        if app_id != self._app_id:
            _logger.error("the key store holds the keys of another app: %s", app_id)
            return AppKeys()
        return keys

    def next(self) -> AppKey:
        """The next key as stored, whichever process made it: another would be approved in vain."""
        key = self.find().next
        if key is None:
            raise Exception("アプリの鍵を保存できません。KeyStore の write で書いたものを、read で読めるか確かめてください。")
        return key

    def make_next(self) -> None:
        """Makes the next key unless there is one: a key an owner requested the approval of must stay."""
        with self._lock:
            keys = self.find()
            if keys.next is None:
                self._save(replace(keys, next=AppKey.generate()))

    def approve_next(self, key: AppKey) -> None:
        """Does nothing unless key is still the next one."""
        with self._lock:
            keys = self.find()
            if keys.next is not None and keys.next.thumbprint() == key.thumbprint():
                self._save(AppKeys(approved=keys.next))

    def _save(self, keys: AppKeys) -> None:
        self._key_store.write(
            json.dumps(
                {
                    "app_id": self._app_id,
                    "approved_key": keys.approved and keys.approved.to_pem(),
                    "next_key": keys.next and keys.next.to_pem(),
                }
            )
        )


def _key(pem: Optional[str]) -> Optional[AppKey]:
    return None if pem is None else AppKey.from_pem(pem)
