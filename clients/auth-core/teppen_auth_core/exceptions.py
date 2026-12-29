class AuthenticationServerException(Exception):
    """The auth app gave no answer the app can use."""


class RefusedByAuthAppException(AuthenticationServerException):
    """An error answer of the auth app's /oauth2 (RFC 6749 §5.2)."""

    def __init__(self, error: str, description: str):
        super().__init__(f"{error}: {description}")
        self.error = error
