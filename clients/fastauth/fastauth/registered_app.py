from dataclasses import dataclass
from functools import lru_cache

from .app_keys import AppKeyRepository
from .approval import Approval, get_approval
from .env import AUTH_APP_ID, AUTH_ISSUER_URL, AUTH_KEY_STORE
from .key_store import import_key_store


@dataclass(frozen=True)
class RegisteredApp:
    """This app, as registered on the auth app."""

    app_id: str
    issuer_url: str
    keys: AppKeyRepository

    def approval(self) -> Approval:
        return get_approval(self.keys.find(), self.app_id, self.issuer_url)

    def keep(self, approval: Approval) -> None:
        """Puts a newly approved key in the place of the one before."""
        key = approval.newly_approved()
        if key is not None:
            self.keys.approve_next(key)


@lru_cache(maxsize=None)
def registered_app() -> RegisteredApp:
    if AUTH_APP_ID is None or AUTH_ISSUER_URL is None or AUTH_KEY_STORE is None:
        raise Exception("環境変数 AUTH_ISSUER_URL・AUTH_APP_ID・AUTH_KEY_STORE が必要です。")
    return RegisteredApp(AUTH_APP_ID, AUTH_ISSUER_URL, AppKeyRepository(AUTH_APP_ID, import_key_store(AUTH_KEY_STORE)))
