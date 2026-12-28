from typing import Any, Dict, List, Optional

import requests

from .api_auth import ApiAuth
from .env import AUTH_APP_HOST, AUTH_APP_PROTOCOL, AUTH_ISSUER_URL, AUTH_KEY_STORE
from .exceptions import AuthenticationServerException
from .model import OrganizationDetail, Organizations, User, Users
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


def _get(path: str, params: Optional[Dict[str, Any]] = None) -> requests.Response:
    return requests.get(
        f"{AUTH_APP_PROTOCOL}://{AUTH_APP_HOST}/api{path}",
        params=params,
        headers=trace_headers(),
        auth=None if AUTH_KEY_STORE is None else ApiAuth(f"{AUTH_ISSUER_URL}/api"),
        timeout=30,
    )


def _body(res: requests.Response) -> Any:
    if res.status_code != 200:
        raise AuthenticationServerException(f"Authentication server error: {res.status_code} {res.text[:200]}")
    return res.json()
