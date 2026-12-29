from flask import Response
from teppen_auth_core import WebAnswer


def response(answer: WebAnswer) -> Response:
    return Response(answer.body, answer.status, list(answer.headers))
