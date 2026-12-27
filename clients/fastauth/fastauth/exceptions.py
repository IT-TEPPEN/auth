class NoTokenException(Exception):
    pass


class AuthenticationServerException(Exception):
    pass


class RefusedByAuthAppException(Exception):
    """An error answer of the auth app's /oauth2 (RFC 6749 §5.2)."""

    def __init__(self, error: str, description: str):
        super().__init__(f"{error}: {description}")
        self.error = error
