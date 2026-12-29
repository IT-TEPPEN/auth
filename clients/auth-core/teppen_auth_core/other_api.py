from dataclasses import dataclass
from typing import Tuple


@dataclass(frozen=True)
class OtherApi:
    """An API of another app that this app calls as the person who is signed in (the auth app's ADR-010
    §2.1), and the scopes it needs there."""

    identifier: str
    scopes: Tuple[str, ...]

    def __init__(self, identifier: str, scope: str, *more: str):
        object.__setattr__(self, "identifier", identifier)
        object.__setattr__(self, "scopes", (scope, *more))
