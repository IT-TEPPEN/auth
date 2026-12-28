from teppen_auth_core import AuthenticationServerException, RefusedByAuthAppException


class NoTokenException(Exception):
    pass


class AppNotApprovedException(AuthenticationServerException):
    """No key of the app is approved, so that it gets no token."""
