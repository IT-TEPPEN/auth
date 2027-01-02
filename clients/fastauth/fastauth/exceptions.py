from teppen_auth_core import (
    AppNotApprovedException as AppNotApprovedException,
    AuthenticationServerException as AuthenticationServerException,
    RefusedByAuthAppException as RefusedByAuthAppException,
)


class NoTokenException(Exception):
    pass
