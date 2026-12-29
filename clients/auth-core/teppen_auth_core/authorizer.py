from dataclasses import dataclass
from typing import Callable, FrozenSet, NoReturn, Optional, Sequence, Tuple, Union

from .access_tokens import AccessTokens
from .caller_api_tokens import CallerApiTokens
from .identities import Person, SystemUser
from .other_api import OtherApi
from .sign_in import SignIn
from .web import RequestRefused, WebRequest


@dataclass(frozen=True)
class Admission:
    """Whom an API lets in: nobody but those it names."""

    kinds: FrozenSet[type]
    # What the token of another app needs. Without scopes, no other app gets in.
    scopes: Tuple[str, ...]

    @classmethod
    def of(cls, kinds: Sequence[type], scopes: Sequence[str]) -> "Admission":
        if not kinds or not set(kinds) <= {Person, SystemUser}:
            raise TypeError("authorize には、通す相手を書いてください。人なら Person、システムユーザーなら SystemUser です。")
        if isinstance(scopes, str) or not all(scopes):
            raise TypeError('scopes は一覧で書いてください。例：scopes=["orders:read"]')
        if SystemUser in kinds and not scopes:
            raise TypeError('SystemUser を通すには、必要なスコープも書いてください。例：scopes=["orders:read"]')
        return cls(frozenset(kinds), tuple(scopes))


class Authorizer:
    """Decides who gets in to the APIs of this app, as clients/contract/README.md says."""

    def __init__(
        self,
        # Those the app has set up.
        sign_in: Optional[SignIn],
        access_tokens: Optional[AccessTokens],
        caller_api_tokens: Optional[CallerApiTokens],
        # Ends the request, as the framework does.
        stop: Callable[[WebRequest, RequestRefused], NoReturn],
    ):
        self._sign_in = sign_in
        self._access_tokens = access_tokens
        self._caller_api_tokens = caller_api_tokens
        self._stop = stop

    def authorize(self, request: WebRequest, admission: Admission) -> Union[Person, SystemUser]:
        """Who makes the request. Ends it unless admission lets them in."""
        try:
            token = request.bearer_token()
            # A token is never made up for by a sign-in: the app that sent it must learn that it is wrong.
            if admission.scopes and (token is not None or Person not in admission.kinds or self._sign_in is None):
                return self._caller(request, token, admission)
            return self._person(request)
        except RequestRefused as e:
            self._stop(request, e)

    def _person(self, request: WebRequest) -> Person:
        sign_in = self._sign_in
        if sign_in is None:
            raise Exception("画面から来た人を通すには、サインインの設定が必要です。")
        profile = sign_in.profile(request)
        return Person(
            id=profile.id,
            client_id=None,
            scopes=frozenset(),
            jti=None,
            profile=profile,
            trade=self._ending(request, lambda api: sign_in.api_token(request, api)),
        )

    def _caller(self, request: WebRequest, token: Optional[str], admission: Admission) -> Union[Person, SystemUser]:
        if self._access_tokens is None:
            raise Exception("ほかのアプリを通すには、API の識別子の設定（AUTH_API_IDENTIFIER）が必要です。")
        caller = self._access_tokens.caller(token, admission.scopes)
        if caller.system_user_id is not None:
            if SystemUser not in admission.kinds:
                raise RequestRefused(403, "この API は、システムユーザーとしては呼べません。人の代わりに呼んでください。")
            return SystemUser(caller.system_user_id, caller.client_id, caller.scopes, caller.jti)
        assert caller.user_id is not None and token is not None
        if Person not in admission.kinds:
            raise RequestRefused(403, "この API は、人の代わりには呼べません。システムユーザーとして呼んでください。")

        def trade(api: OtherApi) -> str:
            if self._caller_api_tokens is None:
                raise Exception("ほかのアプリから来た人として次の API を呼ぶには、アプリの承認の設定（鍵の置き場）が必要です。")
            return self._caller_api_tokens.get(token, api)

        return Person(
            id=caller.user_id,
            client_id=caller.client_id,
            scopes=caller.scopes,
            jti=caller.jti,
            profile=None,
            trade=self._ending(request, trade),
        )

    def _ending(self, request: WebRequest, trade: Callable[[OtherApi], str]) -> Callable[[OtherApi], str]:
        def token_for(api: OtherApi) -> str:
            try:
                return trade(api)
            except RequestRefused as e:
                self._stop(request, e)

        return token_for
