import logging
import re
import secrets
from contextvars import ContextVar
from dataclasses import dataclass
from typing import Dict, Mapping, Optional

# Later versions may append fields; version ff is invalid.
_TRACEPARENT = re.compile(r"(?!ff)[0-9a-f]{2}-(?!0{32})([0-9a-f]{32})-(?!0{16})([0-9a-f]{16})-([0-9a-f]{2})(?:-.*)?")
# The Root of X-Amzn-Trace-Id, which an AWS load balancer adds.
_AMZN_ROOT = re.compile(r"Root=1-([0-9a-f]{8})-([0-9a-f]{24})")


@dataclass(frozen=True)
class _Trace:
    """What traceparent holds (W3C Trace Context). It comes from outside: only for logs, never trusted."""

    trace_id: str
    parent_id: str
    flags: str


_current: ContextVar[Optional[_Trace]] = ContextVar("teppen_auth_trace", default=None)


def continue_trace(headers: Mapping[str, str]) -> None:
    """Continues the trace of the caller of a request, or starts one. headers ignores the case of names."""
    _current.set(_received(headers) or _new())


def start_trace() -> None:
    """Starts a trace where there is no request, such as at the start of a batch job."""
    _current.set(_new())


def trace_headers() -> Dict[str, str]:
    """The headers that carry the trace on to another app of the company; empty outside a trace."""
    trace = _current.get()
    return {} if trace is None else {"traceparent": f"00-{trace.trace_id}-{trace.parent_id}-{trace.flags}"}


class TraceIdFilter(logging.Filter):
    """Gives each log record trace_id, "-" outside a trace. Add it to a handler."""

    def filter(self, record: logging.LogRecord) -> bool:
        trace = _current.get()
        record.trace_id = "-" if trace is None else trace.trace_id
        return True


def _received(headers: Mapping[str, str]) -> Optional[_Trace]:
    if match := _TRACEPARENT.fullmatch(headers.get("traceparent", "")):
        return _Trace(*match.groups())
    for field in headers.get("x-amzn-trace-id", "").split(";"):
        if match := _AMZN_ROOT.fullmatch(field.strip()):
            return _new("".join(match.groups()))
    return None


def _new(trace_id: Optional[str] = None) -> _Trace:
    # Flags 00: nothing here records spans.
    return _Trace(trace_id or secrets.token_hex(16), secrets.token_hex(8), "00")
