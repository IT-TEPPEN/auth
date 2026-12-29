import logging
from typing import Tuple

from .access_tokens import Caller
from .api_tokens import ApiTokens
from .exceptions import AuthenticationServerException, RefusedByAuthAppException
from .other_api import OtherApi
from .registered_app import RegisteredApp
from .web import RequestRefused

_logger = logging.getLogger("teppen_auth")

_ACCESS_TOKEN = "urn:ietf:params:oauth:token-type:access_token"


class CallerApiTokens:
    """The tokens this app goes on to the APIs of other apps with, as the person it is called for: each
    traded for the token it was called with (the auth app's ADR-010 §2.1). Only for an approved app."""

    def __init__(self, app: RegisteredApp):
        self._app = app
        self._tokens = ApiTokens(self._trade)

    def get(self, caller: Caller, token: str, api: OtherApi) -> str:
        """caller came with token. Raises RequestRefused if there is no token for api to have."""
        if caller.user_id is None:
            raise RequestRefused(403, "この API は、人の代わりに呼んでください。システムユーザーとしては呼べません。")
        try:
            return self._tokens.get(token, api)
        except RefusedByAuthAppException as e:
            if e.error == "invalid_request":
                _logger.info("a caller's token cannot be traded: %s", e)
                raise RequestRefused(
                    401,
                    "トークンが使えなくなっています。",
                    (("WWW-Authenticate", 'Bearer error="invalid_token"'),),
                )
            _logger.error("no token for %s", api.identifier, exc_info=e)
            if e.error in ("invalid_target", "invalid_scope"):
                raise RequestRefused(403, "このアプリは、人の代わりにほかのアプリを使うことを許されていません。")
            raise RequestRefused(503, "認証アプリから、ほかのアプリを使うためのトークンを取れません。")
        except AuthenticationServerException as e:
            _logger.error("no token for %s", api.identifier, exc_info=e)
            raise RequestRefused(503, "認証アプリから、ほかのアプリを使うためのトークンを取れません。")

    def _trade(self, token: str, api: OtherApi) -> Tuple[str, float]:
        app = self._app
        return app.token(
            lambda key: {
                "grant_type": "urn:ietf:params:oauth:grant-type:token-exchange",
                "subject_token": token,
                "subject_token_type": _ACCESS_TOKEN,
                "resource": api.identifier,
                "scope": " ".join(api.scopes),
                "client_assertion_type": "urn:ietf:params:oauth:client-assertion-type:jwt-bearer",
                "client_assertion": key.assertion(app.app_id, app.app_id, app.issuer_url),
            },
            key_refused="invalid_client",
        )
