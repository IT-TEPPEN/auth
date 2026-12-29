from dataclasses import dataclass
from datetime import datetime
from typing import Callable, Optional


@dataclass(frozen=True)
class SessionStore:
    """Where the app keeps who is signed in: texts, which are secrets, by key.

    Every process of the app uses the same place. replace is atomic: it writes new only where the
    text is still old, and tells whether it did.
    """

    read: Callable[[str], Optional[str]]
    # add(key, text, expires_at): after expires_at (UTC) the app may delete it.
    add: Callable[[str, str, datetime], None]
    # replace(key, old, new)
    replace: Callable[[str, str, str], bool]
    delete: Callable[[str], None]
