from dataclasses import InitVar, dataclass
from typing import Callable, FrozenSet, Optional

from .app_session import Profile
from .other_api import OtherApi


@dataclass(frozen=True)
class Person:
    """A person, whether they use this app themselves or another app calls it for them."""

    id: int
    # The app that calls for them; None if they use this app themselves.
    client_id: Optional[str]
    # Of the token of that app: what it may do here, and its ID for the audit log.
    scopes: FrozenSet[str]
    jti: Optional[str]
    # Only of who uses this app themselves.
    profile: Optional[Profile]
    # Not a field, so that no copy of a person carries the way to their tokens.
    trade: InitVar[Callable[[OtherApi], str]]

    def __post_init__(self, trade: Callable[[OtherApi], str]) -> None:
        object.__setattr__(self, "_trade", trade)

    def token_for(self, api: OtherApi) -> str:
        """The token to call api with as this person. Ends the request if there is none."""
        trade: Callable[[OtherApi], str] = getattr(self, "_trade")
        return trade(api)


@dataclass(frozen=True)
class SystemUser:
    """A system user of another app, which calls for nobody."""

    id: str
    client_id: str
    scopes: FrozenSet[str]
    jti: str
