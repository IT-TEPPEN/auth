import os
from dataclasses import dataclass
from typing import Callable, Dict, Optional, Tuple

from .app_key import AppKey
from .app_keys import AppKeyRepository
from .approval import Approval, get_approval
from .exceptions import AppNotApprovedException, AuthenticationServerException, RefusedByAuthAppException
from .key_store import KeyStore
from .oauth2 import post_form


@dataclass(frozen=True)
class RegisteredApp:
    """This app, as registered on the auth app, with the key it proves itself with."""

    app_id: str
    issuer_url: str
    # Where this server reaches the auth app; browsers go to issuer_url.
    backchannel_url: str
    keys: AppKeyRepository

    def approval(self) -> Approval:
        return get_approval(self.keys.find(), self.app_id, self.issuer_url, self.backchannel_url)

    def keep(self, approval: Approval) -> None:
        """Puts a newly approved key in the place of the one before."""
        key = approval.newly_approved()
        if key is not None:
            self.keys.approve_next(key)

    def token(self, form: Callable[[AppKey], Dict[str, str]], key_refused: str) -> Tuple[str, float]:
        """Returns the token the auth app gives for form, signed with the approved key, and the seconds
        it lasts. key_refused is the error by which the auth app refuses the key."""
        key = self.keys.find().approved
        refused: Optional[RefusedByAuthAppException] = None
        if key is not None:
            try:
                return self._token(form(key))
            except RefusedByAuthAppException as e:
                if e.error != key_refused:
                    raise
                refused = e
        # Perhaps the next key has been approved since.
        approval = self.approval()
        self.keep(approval)
        now = approval.approved()
        if now is None:
            raise AppNotApprovedException(
                f"アプリ {self.app_id} は、認証アプリで承認されていません。{self.issuer_url}/apps/{self.app_id} で申し込んでください。"
            )
        if key is not None and refused is not None and now.thumbprint() == key.thumbprint():
            raise refused  # not about the key
        return self._token(form(now))

    def _token(self, form: Dict[str, str]) -> Tuple[str, float]:
        answer = post_form(f"{self.backchannel_url}/oauth2/token", form)
        try:
            return str(answer["access_token"]), float(answer["expires_in"])
        except (KeyError, TypeError, ValueError) as e:
            raise AuthenticationServerException("Authentication server error: not a token") from e


def registered_app_from_environment(key_store: KeyStore) -> RegisteredApp:
    missing = [name for name in ("AUTH_ISSUER_URL", "AUTH_APP_ID") if not os.getenv(name)]
    if missing:
        raise Exception(f"アプリの承認には、環境変数 {'・'.join(missing)} が必要です。")
    issuer_url, app_id = os.environ["AUTH_ISSUER_URL"], os.environ["AUTH_APP_ID"]
    return RegisteredApp(app_id, issuer_url, issuer_url, AppKeyRepository(app_id, key_store))
