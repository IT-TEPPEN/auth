from functools import lru_cache

from teppen_auth_core import AppKeyRepository, KeyStore, RegisteredApp

from .env import AUTH_APP_HOST, AUTH_APP_ID, AUTH_APP_PROTOCOL, AUTH_ISSUER_URL, AUTH_KEY_STORE
from .imported import import_variable


@lru_cache(maxsize=None)
def registered_app() -> RegisteredApp:
    if AUTH_APP_ID is None or AUTH_ISSUER_URL is None or AUTH_KEY_STORE is None:
        raise Exception("環境変数 AUTH_ISSUER_URL・AUTH_APP_ID・AUTH_KEY_STORE が必要です。")
    key_store = import_variable("AUTH_KEY_STORE", AUTH_KEY_STORE, KeyStore)
    return RegisteredApp(
        AUTH_APP_ID, AUTH_ISSUER_URL, f"{AUTH_APP_PROTOCOL}://{AUTH_APP_HOST}", AppKeyRepository(AUTH_APP_ID, key_store)
    )
