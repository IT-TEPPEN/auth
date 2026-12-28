import logging
import re

import pytest
import requests
from fastapi import FastAPI
from fastapi.testclient import TestClient

import fastauth.request
from conftest import response
from fastauth import TraceIdFilter, TraceMiddleware, get_user, start_trace, trace_headers
from fastauth.registered_app import registered_app
from fastauth.trace import _current

TRACE_ID = "0af7651916cd43dd8448eb211c80319c"
TRACEPARENT = f"00-{TRACE_ID}-b7ad6b7169203331-01"
OF_ALB = "Self=1-67891234-abcdef012345678912345678;Root=1-67891233-abcdef012345678912345678"


@pytest.fixture(autouse=True)
def no_trace():
    token = _current.set(None)
    yield
    _current.reset(token)


@pytest.fixture
def logged():
    """The lines an app writes with the filter."""
    lines = []

    class Handler(logging.Handler):
        def emit(self, record):
            lines.append(self.format(record))

    handler = Handler()
    handler.addFilter(TraceIdFilter())
    handler.setFormatter(logging.Formatter("%(trace_id)s %(message)s"))
    logger = logging.getLogger("app_of_test")
    logger.addHandler(handler)
    yield lines
    logger.removeHandler(handler)


@pytest.fixture
def client():
    app = FastAPI()
    app.add_middleware(TraceMiddleware)

    @app.get("/sync")
    def sync():
        logging.getLogger("app_of_test").warning("here")
        return trace_headers()

    @app.get("/async")
    async def asynchronous():
        logging.getLogger("app_of_test").warning("here")
        return trace_headers()

    return TestClient(app)


@pytest.mark.parametrize("path", ["/sync", "/async"])
def test_continues_the_trace_of_the_caller(client, logged, path):
    assert client.get(path, headers={"traceparent": TRACEPARENT}).json() == {"traceparent": TRACEPARENT}
    assert logged == [f"{TRACE_ID} here"]


@pytest.mark.parametrize(
    "headers, trace_id",
    [
        ({"traceparent": f"01-{TRACE_ID}-b7ad6b7169203331-01-later"}, TRACE_ID),
        ({"X-Amzn-Trace-Id": OF_ALB}, "67891233abcdef012345678912345678"),
        ({"traceparent": "x", "X-Amzn-Trace-Id": OF_ALB}, "67891233abcdef012345678912345678"),
        ({"traceparent": TRACEPARENT, "X-Amzn-Trace-Id": OF_ALB}, TRACE_ID),
    ],
)
def test_reads_the_headers_as_the_auth_app_does(client, headers, trace_id):
    sent = client.get("/sync", headers=headers).json()["traceparent"]

    assert re.fullmatch(f"00-{trace_id}-[0-9a-f]{{16}}-[0-9a-f]{{2}}", sent)


@pytest.mark.parametrize(
    "headers",
    [
        {},
        {"traceparent": TRACEPARENT.upper()},
        {"traceparent": f"ff-{TRACE_ID}-b7ad6b7169203331-01"},
        {"traceparent": f"00-{'0' * 32}-b7ad6b7169203331-01"},
        {"traceparent": f"00-{TRACE_ID}-{'0' * 16}-01"},
        {"traceparent": f"00-{TRACE_ID} level=ERROR"},
        {"X-Amzn-Trace-Id": "Root=1-67891233-x"},
    ],
)
def test_starts_a_trace_for_each_request_without_a_usable_one(client, headers):
    first, second = (client.get("/sync", headers=headers).json()["traceparent"] for _ in range(2))

    assert re.fullmatch("00-[0-9a-f]{32}-[0-9a-f]{16}-00", first)
    assert first[:35] != second[:35]
    assert TRACE_ID not in first


def test_a_job_starts_its_own_trace(logged):
    logger = logging.getLogger("app_of_test")
    logger.warning("before")
    assert trace_headers() == {}

    start_trace()
    logger.warning("in the job")
    trace_id = trace_headers()["traceparent"].split("-")[1]
    assert logged == ["- before", f"{trace_id} in the job"]


def test_calls_to_the_auth_app_carry_the_trace(monkeypatch, auth_app, app_keys_module):
    keys = registered_app().keys
    keys.make_next()
    key = keys.next()
    auth_app.set(key.public_jwk(), "approved")
    keys.approve_next(key)
    sent = []

    def get(url, params, headers, timeout):
        sent.append(headers)
        return response(404, {})

    monkeypatch.setattr(fastauth.request.requests, "get", get)
    start_trace()
    get_user(12)

    assert auth_app.headers == trace_headers()
    assert sent == [{"Authorization": "Bearer token-1", **trace_headers()}]
