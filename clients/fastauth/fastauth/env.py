import os
from urllib.parse import urlsplit

JWKS_ENDPOINT = os.getenv("JWKS_ENDPOINT")
JWT_ALGORITHM = "RS256"
HOST_RESOURCE_APP = os.getenv("HOST_RESOURCE_APP")

if JWKS_ENDPOINT is None:
    raise Exception("環境変数 JWKS_ENDPOINT は必須です。")

AUTH_APP_HOST = JWKS_ENDPOINT.split("/")[2]
AUTH_APP_PROTOCOL = JWKS_ENDPOINT.split(":")[0]

os.environ["NO_PROXY"] = AUTH_APP_HOST

# The app's registration on the auth app. AUTH_ISSUER_URL is the auth app's ISSUER_URL, which the app
# names in what it signs; requests go to the host of JWKS_ENDPOINT. AUTH_KEY_STORE is the KeyStore of
# the app, as module:variable: one place for all that uses the key.
AUTH_ISSUER_URL = os.getenv("AUTH_ISSUER_URL") or None
AUTH_APP_ID = os.getenv("AUTH_APP_ID") or None
AUTH_KEY_STORE = os.getenv("AUTH_KEY_STORE") or None
# The system user the app calls the auth app's API as.
AUTH_SYSTEM_USER_ID = os.getenv("AUTH_SYSTEM_USER_ID") or None

# The API this app serves to other apps: its identifier, as the auth app shows it.
AUTH_API_IDENTIFIER = os.getenv("AUTH_API_IDENTIFIER") or None

# Single sign-on: people sign in to this app with the auth app. AUTH_APP_URL is this app's own URL, as
# browsers see it; AUTH_SESSION_STORE is the SessionStore of the app, as module:variable.
AUTH_CLIENT_SECRET = os.getenv("AUTH_CLIENT_SECRET") or None
AUTH_APP_URL = os.getenv("AUTH_APP_URL") or None
AUTH_SESSION_STORE = os.getenv("AUTH_SESSION_STORE") or None

if len({value is None for value in (AUTH_CLIENT_SECRET, AUTH_APP_URL, AUTH_SESSION_STORE)}) > 1:
    raise Exception("環境変数 AUTH_CLIENT_SECRET・AUTH_APP_URL・AUTH_SESSION_STORE は、すべて設定するか、どれも設定しないでください。")

if (AUTH_APP_ID is None) != (AUTH_KEY_STORE is None and AUTH_CLIENT_SECRET is None):
    raise Exception(
        "環境変数 AUTH_APP_ID は、AUTH_KEY_STORE か AUTH_CLIENT_SECRET と一緒に設定してください。どちらを使うにも AUTH_APP_ID が必要です。"
    )

if AUTH_SYSTEM_USER_ID is not None and AUTH_KEY_STORE is None:
    raise Exception("環境変数 AUTH_SYSTEM_USER_ID には、AUTH_APP_ID と AUTH_KEY_STORE も必要です。")

if AUTH_ISSUER_URL is None and (AUTH_APP_ID is not None or AUTH_API_IDENTIFIER is not None):
    raise Exception("環境変数 AUTH_APP_ID と AUTH_API_IDENTIFIER には、AUTH_ISSUER_URL も必要です。")

if AUTH_APP_URL is not None:
    _url = urlsplit(AUTH_APP_URL)
    if _url.scheme not in ("http", "https") or not _url.hostname or _url.query or _url.fragment or AUTH_APP_URL.endswith("/"):
        raise Exception(f"環境変数 AUTH_APP_URL は、http か https の URL を、末尾の / なしで設定してください: {AUTH_APP_URL}")

# The audiences decode_v2 accepts tokens for. An app that receives none of those tokens, such as a
# batch, has none.
JWT_AUDIENCE = []

if HOST_RESOURCE_APP is None:
    if AUTH_APP_ID is None and AUTH_API_IDENTIFIER is None:
        raise Exception("環境変数 HOST_RESOURCE_APP は必須です。")
elif "://" in HOST_RESOURCE_APP:
    JWT_AUDIENCE.append(HOST_RESOURCE_APP)
    JWT_AUDIENCE.append(HOST_RESOURCE_APP.split("://")[1])
else:
    JWT_AUDIENCE.append(HOST_RESOURCE_APP)
    JWT_AUDIENCE.append(f"http://{HOST_RESOURCE_APP}")
    JWT_AUDIENCE.append(f"https://{HOST_RESOURCE_APP}")
