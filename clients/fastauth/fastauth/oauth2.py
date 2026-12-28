from typing import Dict

import requests

from .env import AUTH_APP_HOST, AUTH_APP_PROTOCOL
from .exceptions import AuthenticationServerException, RefusedByAuthAppException
from .trace import trace_headers


def post_form(path: str, form: Dict[str, str]) -> dict:
    """Calls an endpoint of the auth app under /oauth2, whose errors are RFC 6749 §5.2."""
    try:
        res = requests.post(
            f"{AUTH_APP_PROTOCOL}://{AUTH_APP_HOST}/oauth2/{path}",
            data=form,
            headers=trace_headers(),
            timeout=10,
            allow_redirects=False,
        )
        answer = res.json()
    except requests.RequestException as e:  # no answer, or not JSON
        raise AuthenticationServerException("Authentication server error") from e
    if not isinstance(answer, dict):
        raise AuthenticationServerException("Authentication server error: not an object")
    if res.status_code == 200:
        return answer
    if res.status_code < 500 and "error" in answer:
        raise RefusedByAuthAppException(answer["error"], answer.get("error_description", ""))
    raise AuthenticationServerException(f"Authentication server error: {res.status_code}")
