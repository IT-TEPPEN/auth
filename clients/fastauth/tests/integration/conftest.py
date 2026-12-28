"""Runs fastauth against the auth app image, started the same way as apitest (Testcontainers).

TARGET_IMAGE picks the image (default auth:local, built from the repository root).
"""

import importlib
import os
import sys
from pathlib import Path

import pytest
import requests

sys.path.insert(0, str(Path(__file__).resolve().parents[4] / "apitest"))

from support.api import AuthApi, TestUser, new_employee_num  # noqa: E402
from support.stack import AuthStack, StackSettings  # noqa: E402

# A usecase the stack allows (StackSettings.allowed_application_hosts): user tokens for it have
# aud "other_app", and fastauth accepts "other_app", "http://other_app" and "https://other_app".
RESOURCE_APP = "other_app"


@pytest.fixture(scope="session")
def stack():
    s = AuthStack(StackSettings(allow_http_urls=True)).start()
    yield s
    s.stop()


@pytest.fixture(scope="session")
def app_id(stack, admin):
    """An app on the auth app, which admin owns."""
    res = admin.session.post(f"{stack.api_url}/api/v3/apps", json={"name": "fastauth"})
    assert res.status_code == 201, res.text
    return res.json()["id"]


@pytest.fixture(scope="session")
def fastauth(stack, app_id):
    # fastauth reads its settings when it is imported, so it is imported once the stack is up.
    os.environ["JWKS_ENDPOINT"] = f"{stack.api_url}/api/tokens/jwks"
    os.environ["HOST_RESOURCE_APP"] = RESOURCE_APP
    os.environ["AUTH_ISSUER_URL"] = f"https://{stack.settings.ap_host}"
    os.environ["AUTH_APP_ID"] = app_id
    return importlib.import_module("fastauth")


@pytest.fixture(scope="session")
def base_url(stack):
    return f"{stack.api_url}/api"


@pytest.fixture(scope="session")
def api(stack, base_url):
    return AuthApi(base_url, stack.mailbox)


@pytest.fixture(scope="session")
def admin(api, stack) -> TestUser:
    return api.sign_in(stack.settings.admin_email, stack.settings.admin_password)


@pytest.fixture
def user(api, admin) -> TestUser:
    # phs_number is set: fastauth's User and UserBase require it
    return api.new_user(admin, employee_num=new_employee_num(), phs_number="1234")


@pytest.fixture
def user_token(base_url, user):
    def issue(usecase=RESOURCE_APP):
        res = user.session.post(f"{base_url}/tokens", json={"usecase": usecase})
        assert res.status_code == 200, res.text
        return res.json()["access_token"]

    return issue


@pytest.fixture
def anonymous():
    with requests.Session() as session:
        yield session
