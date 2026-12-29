from starlette.datastructures import Headers
from starlette.types import ASGIApp, Receive, Scope, Send
from teppen_auth_core import TraceIdFilter, continue_trace, start_trace, trace_headers

__all__ = ["TraceIdFilter", "TraceMiddleware", "start_trace", "trace_headers"]


class TraceMiddleware:
    """Continues the trace of the caller, or starts one, for each request."""

    def __init__(self, app: ASGIApp):
        self.app = app

    async def __call__(self, scope: Scope, receive: Receive, send: Send) -> None:
        if scope["type"] in ("http", "websocket"):
            # Not ended here: the server logs an unhandled exception after this returns, in the same
            # task, which is of this request alone.
            continue_trace(Headers(scope=scope))
        await self.app(scope, receive, send)
