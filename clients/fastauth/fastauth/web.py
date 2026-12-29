from typing import Callable

from fastapi import Request
from fastapi.responses import Response
from teppen_auth_core import WebAnswer, WebRequest


def endpoint(answer: Callable[[WebRequest], WebAnswer]) -> Callable[[Request], Response]:
    def answered_by(request: Request) -> Response:
        given = answer(web_request(request))
        res = Response(given.body, given.status)
        for name, value in given.headers:
            res.headers.append(name, value)
        return res

    return answered_by


def web_request(request: Request) -> WebRequest:
    return WebRequest(
        method=request.method,
        path=request.url.path,
        query=request.url.query,
        origin=request.headers.get("Origin"),
        accept=request.headers.get("Accept", ""),
        cookies=request.cookies,
        authorization=request.headers.get("Authorization"),
    )
