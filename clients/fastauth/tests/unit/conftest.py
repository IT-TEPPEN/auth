import os

# fastauth reads these when it is imported, so they are set before any test module imports it.
os.environ["JWKS_ENDPOINT"] = "http://auth.example.com/api/tokens/jwks"
os.environ["HOST_RESOURCE_APP"] = "app.example.com"
os.environ["AUTH_ISSUER_URL"] = "https://auth.example.com"
os.environ["AUTH_APP_ID"] = "app-a1b2c3d4"
