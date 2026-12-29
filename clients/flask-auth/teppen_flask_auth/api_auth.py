import os
from typing import Optional

from flask import current_app
from teppen_auth_core import SystemUserAuth, SystemUserTokens

from .setup_page import SYSTEM_USER_TOKENS


class ApiAuth(SystemUserAuth):
    """requests' auth= for the API of another app: calls it as a system user of this app.

    api_identifier is the identifier of that API, as the auth app shows it. Outside a request, as in a
    job, it needs app.app_context().
    """

    def __init__(self, api_identifier: str, system_user_id: Optional[str] = None):
        super().__init__(_tokens, system_user_id or os.getenv("AUTH_SYSTEM_USER_ID"), api_identifier)


def _tokens() -> SystemUserTokens:
    tokens: Optional[SystemUserTokens] = current_app.extensions.get(SYSTEM_USER_TOKENS)
    if tokens is None:
        raise Exception("システムユーザーとして API を呼ぶには、アプリの承認の設定（add_auth_setup）が必要です。")
    return tokens
