import hashlib
import json
import logging
import secrets
import time
from dataclasses import asdict, dataclass, replace
from datetime import datetime, timezone
from typing import Any, Dict, Optional, Tuple

from .exceptions import AuthenticationServerException, RefusedByAuthAppException
from .oidc import OidcClient, Tokens
from .session_store import SessionStore

_logger = logging.getLogger("teppen_auth")

# As long as a sign-in of the auth app lasts at most (its ADR-027 §2).
SESSION_SECONDS = 30 * 24 * 3600
_CHECK_AFTER_SECONDS = 300
# Longer than the requests of one check may take.
_CLAIM_SECONDS = 25
_WAIT_SECONDS = 10


@dataclass(frozen=True)
class UserOrganization:
    id: int
    name: str
    full_name: str


@dataclass(frozen=True)
class SignedInUser:
    """Who is signed in, as the auth app said within the last minutes. Without a profile there, the
    names and numbers are None; organizations is None if the app may not read them."""

    id: int
    email: Optional[str]
    name: Optional[str]
    last_name: Optional[str]
    first_name: Optional[str]
    employee_num: Optional[str]
    phs_number: Optional[str]
    organizations: Optional[Tuple[UserOrganization, ...]]


@dataclass(frozen=True)
class Session:
    # All times are of time.time: every process of the app reads them.
    user: SignedInUser
    access_token: str
    refresh_token: str
    id_token: str
    checked_at: float
    expires_at: float
    # One request checks at a time: a refresh token used twice stops every sign-in of the person.
    claimed_until: float = 0.0
    # What the sign-in asked for (OidcClient.asks_for).
    asked_for: str = ""


class AppSessions:
    """Who is signed in to this app, by the session ID in the browser's cookie."""

    def __init__(self, store: SessionStore, client: OidcClient):
        self._store = store
        self._client = client

    def start(self, subject: str, tokens: Tokens, asked_for: str) -> str:
        """Returns the ID of a new session."""
        now = time.time()
        session = Session(
            user=self._read_user(subject, tokens.access_token),
            access_token=tokens.access_token,
            refresh_token=tokens.refresh_token,
            id_token=tokens.id_token,
            checked_at=now,
            expires_at=now + SESSION_SECONDS,
            asked_for=asked_for,
        )
        session_id = secrets.token_urlsafe(32)
        self._store.add(_key(session_id), _text(session), datetime.fromtimestamp(session.expires_at, timezone.utc))
        return session_id

    def find_id_token(self, session_id: str) -> Optional[str]:
        session = _parse(self._store.read(_key(session_id)))
        return None if session is None else session.id_token

    def end(self, session_id: str) -> None:
        self._store.delete(_key(session_id))

    def find(self, session_id: str, refused_token: Optional[str] = None) -> Optional[Session]:
        """None if nobody is signed in any more, or has yet to be asked for something the app now needs.
        The access token is another one than refused_token. Raises AuthenticationServerException if the
        auth app cannot be asked when it has to be."""
        key = _key(session_id)
        give_up_at = time.monotonic() + _WAIT_SECONDS
        while True:
            text = self._store.read(key)
            session = _parse(text)
            now = time.time()
            if text is None or session is None or now >= session.expires_at:
                return None
            if not set(self._client.asks_for.split()) <= set(session.asked_for.split()):
                return None
            if now < session.checked_at + _CHECK_AFTER_SECONDS and session.access_token != refused_token:
                return session
            if now >= session.claimed_until:
                claimed = _text(replace(session, claimed_until=now + _CLAIM_SECONDS))
                if self._store.replace(key, text, claimed):
                    return self._check(key, claimed, session)
            elif time.monotonic() >= give_up_at:
                raise AuthenticationServerException("another request is still asking the auth app")
            else:
                time.sleep(0.1)

    def _check(self, key: str, stored: str, session: Session) -> Optional[Session]:
        """Asks the auth app whether the person is still signed in, and who they are now. stored is the
        claimed text; session is what it holds without the claim."""
        try:
            tokens = self._client.refresh(session.refresh_token)
            # Kept before anything else can fail: the one before may not be used again.
            session = replace(
                session,
                access_token=tokens.access_token,
                refresh_token=tokens.refresh_token,
                id_token=tokens.id_token,
            )
            kept = _text(replace(session, claimed_until=time.time() + _CLAIM_SECONDS))
            if not self._store.replace(key, stored, kept):
                return None  # signed out meanwhile
            stored = kept
            user = self._read_user(str(session.user.id), tokens.access_token)
        except RefusedByAuthAppException as e:
            if e.error == "invalid_grant":
                self._store.delete(key)
                return None
            self._store.replace(key, stored, _text(session))
            raise
        except AuthenticationServerException:
            self._store.replace(key, stored, _text(session))
            raise
        checked = replace(session, user=user, checked_at=time.time())
        return checked if self._store.replace(key, stored, _text(checked)) else None

    def _read_user(self, subject: str, access_token: str) -> SignedInUser:
        claims = self._client.user_info(access_token)
        # OIDC Core §5.3.2: the answer may not be about another person.
        if claims.get("sub") != subject:
            raise AuthenticationServerException("Authentication server error: userinfo of another person")
        organizations = claims.get("organizations")
        return SignedInUser(
            id=int(subject),
            email=claims.get("email"),
            name=claims.get("name"),
            last_name=claims.get("family_name"),
            first_name=claims.get("given_name"),
            employee_num=claims.get("employee_num"),
            phs_number=claims.get("phs_number"),
            organizations=None
            if organizations is None
            else tuple(UserOrganization(o["id"], o["name"], o["full_name"]) for o in organizations),
        )


def _key(session_id: str) -> str:
    """The store holds only the hash: who reads it cannot take over a session."""
    return hashlib.sha256(session_id.encode()).hexdigest()


def _text(session: Session) -> str:
    return json.dumps(asdict(session))


def _parse(text: Optional[str]) -> Optional[Session]:
    if text is None:
        return None
    try:
        stored: Dict[str, Any] = json.loads(text)
        user = stored["user"]
        if user["organizations"] is not None:
            user["organizations"] = tuple(UserOrganization(**o) for o in user["organizations"])
        return Session(**{**stored, "user": SignedInUser(**user)})
    except (ValueError, KeyError, TypeError) as e:
        # The kind only: the message could quote the secret.
        _logger.error("a session in the session store cannot be read (%s)", type(e).__name__)
        return None
