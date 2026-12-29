import json
from dataclasses import dataclass
from typing import Callable, Mapping, Optional, Tuple


@dataclass(frozen=True)
class WebRequest:
    """What the sign-in reads of a request, whichever the framework."""

    method: str
    path: str  # as sent
    query: str  # as sent, without the ?
    origin: Optional[str]  # the Origin header
    accept: str  # the Accept header
    cookies: Mapping[str, str]

    def shows_a_page(self) -> bool:
        """The browser shows the answer itself: a link or a form, not a call of a script."""
        # Not Sec-Fetch-Mode: browsers leave it out for apps on http.
        return "text/html" in self.accept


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

    def __init__(self, status: int, message: str, headers: Tuple[Tuple[str, str], ...] = ()):
        super().__init__(message)
        self.status = status
        self.message = message
        self.headers = headers

    def answer(self) -> WebAnswer:
        return json_answer(self.status, {"detail": self.message}, *self.headers)


def json_answer(status: int, value: dict, *headers: Tuple[str, str]) -> WebAnswer:
    return WebAnswer(
        status,
        (("Content-Type", "application/json"), ("Cache-Control", "no-store"), *headers),
        json.dumps(value, ensure_ascii=False),
    )
