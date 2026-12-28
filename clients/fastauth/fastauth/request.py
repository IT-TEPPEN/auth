from functools import lru_cache
from typing import Any, Dict, List, Optional

import requests

from .env import AUTH_APP_HOST, AUTH_APP_ID, AUTH_APP_PROTOCOL, AUTH_SYSTEM_USER_ID
from .exceptions import AuthenticationServerException
from .model import OrganizationDetail, Organizations, User, Users
from .registered_app import registered_app
from .system_user_token import SystemUserToken
from .trace import trace_headers

__all__ = ["get_user", "get_users", "get_organization", "get_organizations"]


def get_user(user_id: int) -> Optional[User]:
    res = _get(f"/users/{user_id}")
    return None if res.status_code == 404 else User.model_validate(_body(res))


def get_users(
    user_ids: Optional[List[int]] = None,
    email: Optional[str] = None,
    only_before_assign: bool = False,
) -> Users:
    params: Dict[str, Any] = {}
    if user_ids is not None:
        params["user_id"] = user_ids
    if email is not None:
        params["email"] = email
    if only_before_assign:
        params["only_before_assign"] = "True"
    return Users.model_validate(_body(_get("/users", params)))


def get_organization(id: int) -> Optional[OrganizationDetail]:
    res = _get(f"/organizations/{id}")
    return None if res.status_code == 404 else OrganizationDetail.model_validate(_body(res))


def get_organizations() -> Organizations:
    return Organizations.model_validate(_body(_get("/organizations")))


@lru_cache(maxsize=None)
def _token() -> SystemUserToken:
    if AUTH_SYSTEM_USER_ID is None:
        raise Exception(
            "認証アプリの API を呼ぶには、環境変数 AUTH_SYSTEM_USER_ID が必要です。認証アプリのアプリの画面で作ったシステムユーザーの ID を設定してください。"
        )
    return SystemUserToken(registered_app(), AUTH_SYSTEM_USER_ID)


def _get(path: str, params: Optional[Dict[str, Any]] = None) -> requests.Response:
    if AUTH_APP_ID is None:
        return _send(path, params, {})
    # Never without the token instead: that would hide a wrong setting.
    token = _token().get()
    res = _send(path, params, {"Authorization": f"Bearer {token}"})
    if res.status_code != 401:
        return res
    _token().discard(token)
    return _send(path, params, {"Authorization": f"Bearer {_token().get()}"})


def _send(path: str, params: Optional[Dict[str, Any]], headers: Dict[str, str]) -> requests.Response:
    return requests.get(
        f"{AUTH_APP_PROTOCOL}://{AUTH_APP_HOST}/api{path}",
        params=params,
        headers={**headers, **trace_headers()},
        timeout=30,
    )


def _body(res: requests.Response) -> Any:
    if res.status_code != 200:
        raise AuthenticationServerException(f"Authentication server error: {res.status_code} {res.text[:200]}")
    return res.json()
