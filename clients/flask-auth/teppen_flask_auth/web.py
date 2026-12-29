from typing import Callable
from urllib.parse import quote

from flask import Response, request
from teppen_auth_core import WebAnswer, WebRequest


def response(answer: WebAnswer) -> Response:
    return Response(answer.body, answer.status, list(answer.headers))


def view(answer: Callable[[WebRequest], WebAnswer]) -> Callable[[], Response]:
    return lambda: response(answer(web_request()))


def web_request() -> WebRequest:
    return WebRequest(
        method=request.method,
        path=quote(request.path),
        query=request.query_string.decode("latin-1"),
        origin=request.headers.get("Origin"),
        accept=request.headers.get("Accept", ""),
        cookies=request.cookies,
        authorization=request.headers.get("Authorization"),
    )
