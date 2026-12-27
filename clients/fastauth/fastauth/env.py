import os

JWKS_ENDPOINT = os.getenv("JWKS_ENDPOINT")
JWT_ALGORITHM = "RS256"
HOST_RESOURCE_APP = os.getenv("HOST_RESOURCE_APP")

if JWKS_ENDPOINT is None:
    raise Exception("環境変数 JWKS_ENDPOINT は必須です。")

if HOST_RESOURCE_APP is None:
    raise Exception("環境変数 HOST_RESOURCE_APP は必須です。")

JWT_AUDIENCE = []

if "://" in HOST_RESOURCE_APP:
    JWT_AUDIENCE.append(HOST_RESOURCE_APP)
    JWT_AUDIENCE.append(HOST_RESOURCE_APP.split("://")[1])
else:
    JWT_AUDIENCE.append(HOST_RESOURCE_APP)
    JWT_AUDIENCE.append(f"http://{HOST_RESOURCE_APP}")
    JWT_AUDIENCE.append(f"https://{HOST_RESOURCE_APP}")

AUTH_APP_HOST = JWKS_ENDPOINT.split("/")[2]
AUTH_APP_PROTOCOL = JWKS_ENDPOINT.split(":")[0]

os.environ["NO_PROXY"] = AUTH_APP_HOST

# The app's registration on the auth app. AUTH_ISSUER_URL is the auth app's ISSUER_URL, which the app
# names in what it signs; requests go to the host of JWKS_ENDPOINT.
AUTH_ISSUER_URL = os.getenv("AUTH_ISSUER_URL") or None
AUTH_APP_ID = os.getenv("AUTH_APP_ID") or None

if (AUTH_ISSUER_URL is None) != (AUTH_APP_ID is None):
    raise Exception("環境変数 AUTH_ISSUER_URL と AUTH_APP_ID は、両方を設定するか、どちらも設定しないでください。")
