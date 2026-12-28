from dataclasses import dataclass
from typing import Callable, Mapping, Optional, Tuple


@dataclass(frozen=True)
class WebRequest:
    """What the sign-in reads of a request, whichever the framework."""

    method: str
    query: str  # as sent, without the ?
    origin: Optional[str]  # the Origin header
    cookies: Mapping[str, str]


@dataclass(frozen=True)
class WebAnswer:
    status: int
    headers: Tuple[Tuple[str, str], ...]  # Set-Cookie can come more than once
    body: str = ""


@dataclass(frozen=True)
class Route:
    method: str
    path: str
    answer: Callable[[WebRequest], WebAnswer]


class RequestRefused(Exception):
    """The request may not go on; answered with status."""

    def __init__(self, status: int, message: str):
        super().__init__(message)
        self.status = status
        self.message = message
