from functools import partial
from typing import Optional

import requests
from requests.auth import AuthBase

from .env import AUTH_SYSTEM_USER_ID
from .system_user_token import system_user_token
from .trace import trace_headers

__all__ = ["ApiAuth"]


class ApiAuth(AuthBase):
    """requests' auth= for the API of another app: calls it as a system user of this app.

    api_identifier is the identifier of that API, as the auth app shows it.
    """

    def __init__(self, api_identifier: str, system_user_id: Optional[str] = None):
        system_user_id = system_user_id or AUTH_SYSTEM_USER_ID
        if system_user_id is None:
            raise Exception(
                "API を呼ぶには、環境変数 AUTH_SYSTEM_USER_ID が必要です。認証アプリのアプリの画面で作ったシステムユーザーの ID を設定してください。"
            )
        self._api_identifier = api_identifier
        self._system_user_id = system_user_id

    def __call__(self, r: requests.PreparedRequest) -> requests.PreparedRequest:
        # Never sent without the token instead: that would hide a wrong setting.
        token = system_user_token(self._system_user_id, self._api_identifier).get()
        r.headers.update({"Authorization": f"Bearer {token}", **trace_headers()})
        body_at = r.body.tell() if hasattr(r.body, "tell") else None
        r.register_hook("response", partial(self._renew_once, token, body_at))
        return r

    def _renew_once(
        self, refused: str, body_at: Optional[int], res: requests.Response, **kwargs
    ) -> requests.Response:
        """Sends the request again with a new token if refused was refused."""
        # A redirect to another host comes here too, without the token: it must not get one.
        if res.status_code != 401 or res.request.headers.get("Authorization") != f"Bearer {refused}":
            return res
        again = res.request.copy()
        if body_at is not None:
            again.body.seek(body_at)
        elif not isinstance(again.body, (str, bytes, type(None))):
            return res  # a body that can be read only once
        token = system_user_token(self._system_user_id, self._api_identifier)
        token.discard(refused)
        again.headers["Authorization"] = f"Bearer {token.get()}"
        res.content  # read to the end, so that the connection can be used again
        res.close()
        answer = res.connection.send(again, **kwargs)
        answer.history.append(res)
        answer.request = again
        return answer
