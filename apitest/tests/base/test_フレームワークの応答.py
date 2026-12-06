"""API の外側で FastAPI・Starlette が返す応答（404・405・転送・CORS・ドキュメント）の検証。

移行先の実装も、クライアントから見て同じ応答を返す必要がある。
"""

import re

import pytest
import requests


def is_app_page(response):
    """フロントエンドを同じコンテナで配信する構成では、/api の外はアプリの画面 (index.html) を返す。"""
    return response.status_code == 200 and response.headers["content-type"].startswith("text/html")


def test_存在しないパスはJSONの404(base_url, stack):
    for url in [f"{base_url}/no-such-endpoint", f"{stack.api_url}/api"]:
        response = requests.get(url)

        assert response.status_code == 404
        assert response.headers["content-type"] == "application/json"
        assert response.json() == {"detail": "Not Found"}


def test_APIの外のパスはJSONの404か画面(stack):
    response = requests.get(f"{stack.api_url}/no-such-page")

    if not is_app_page(response):
        assert response.status_code == 404
        assert response.json() == {"detail": "Not Found"}


@pytest.mark.parametrize(
    "method, path, allow",
    [
        # FastAPI はメソッドごとにルートを作るので、Allow はそのパスで最初に登録したルートのメソッドだけ
        ("PUT", "/auth/sign-in", "GET"),
        ("DELETE", "/organizations", "GET"),
        ("PUT", "/v2/system-users/x/access-keys/y", "GET"),
        ("HEAD", "/health-check", "GET"),
    ],
)
def test_許可されていないメソッドは405とAllow(base_url, method, path, allow):
    response = requests.request(method, f"{base_url}{path}")

    assert response.status_code == 405
    assert response.headers["allow"] == allow
    if method != "HEAD":
        assert response.json() == {"detail": "Method Not Allowed"}


@pytest.mark.parametrize(
    "method, path, location",
    [
        ("GET", "/organizations/?a=1", "/api/organizations?a=1"),
        ("GET", "/organizations//", "/api/organizations"),
        ("POST", "/auth/sign-in/", "/api/auth/sign-in"),
        ("GET", "/organizations/1/", "/api/organizations/1"),
    ],
)
def test_末尾のスラッシュが違うと307で転送する(stack, base_url, method, path, location):
    response = requests.request(method, f"{base_url}{path}", allow_redirects=False)

    assert response.status_code == 307
    # Host ヘッダーから組み立てた絶対 URL
    assert response.headers["location"] == f"{stack.api_url}{location}"
    assert response.content == b""


def test_ドキュメント(stack):
    # API だけの構成では /docs へ転送し、画面も配信する構成ではアプリのトップを返す
    root = requests.get(f"{stack.api_url}/", allow_redirects=False)
    if not is_app_page(root):
        assert root.status_code == 307
        assert root.headers["location"] == "/docs"

    for path in ["/docs", "/redoc", "/docs/oauth2-redirect"]:
        response = requests.get(f"{stack.api_url}{path}")
        assert response.status_code == 200, path
        assert response.headers["content-type"] == "text/html; charset=utf-8"

    openapi = requests.get(f"{stack.api_url}/openapi.json")
    assert openapi.status_code == 200
    assert "/api/v2/system-users" in openapi.json()["paths"]


def test_CORSのプリフライトはどのパスでも答える(base_url):
    response = requests.options(
        f"{base_url}/no-such-endpoint",
        headers={
            "Origin": "http://front.example",
            "Access-Control-Request-Method": "POST",
            "Access-Control-Request-Headers": "content-type, x-custom",
        },
    )

    assert response.status_code == 200
    assert response.text == "OK"
    # CORS_ALLOWED_ORIGINS が未設定なら、すべてのオリジンを許可する
    assert response.headers["access-control-allow-origin"] == "http://front.example"
    assert response.headers["access-control-allow-credentials"] == "true"
    assert response.headers["access-control-allow-methods"] == "DELETE, GET, HEAD, OPTIONS, PATCH, POST, PUT"
    assert response.headers["access-control-allow-headers"] == "content-type, x-custom"
    assert response.headers["access-control-max-age"] == "600"
    assert response.headers["vary"] == "Origin"


def test_CORSのプリフライトで知らないメソッドは400(base_url):
    response = requests.options(
        f"{base_url}/health-check",
        headers={"Origin": "http://front.example", "Access-Control-Request-Method": "TRACE"},
    )

    assert response.status_code == 400
    assert response.text == "Disallowed CORS method"


def test_CORSの通常のリクエスト(base_url):
    response = requests.get(f"{base_url}/health-check", headers={"Origin": "http://front.example"})
    assert response.headers["access-control-allow-origin"] == "*"
    assert response.headers["access-control-allow-credentials"] == "true"

    # Cookie を送るリクエストには、* ではなくオリジンそのものを返す
    response = requests.get(
        f"{base_url}/health-check", headers={"Origin": "http://front.example", "Cookie": "a=b"}
    )
    assert response.headers["access-control-allow-origin"] == "http://front.example"
    assert response.headers["vary"] == "Origin"

    response = requests.get(f"{base_url}/health-check")
    assert "access-control-allow-origin" not in response.headers


def test_JSONの応答と204の応答のContentType(base_url, admin, user1):
    response = requests.get(f"{base_url}/organizations")
    assert response.headers["content-type"] == "application/json"

    response = admin.session.delete(f"{base_url}/auth/sign-in")
    assert response.status_code == 204
    assert response.headers["content-type"] == "application/json"


def test_サインアウトはCookieを消す(base_url, user1):
    response = user1.session.delete(f"{base_url}/auth/sign-in")

    cookies = response.raw.headers.getlist("set-cookie")
    assert len(cookies) == 2
    for name, cookie in zip(["access_token", "refresh_token"], sorted(cookies)):
        value, _, attrs = cookie.partition("; ")
        assert value == f'{name}=""'
        assert attrs.startswith("expires=")
        assert attrs.endswith("GMT; Max-Age=0; Path=/; SameSite=lax")


def test_サインインのCookie(base_url, settings):
    response = requests.post(
        f"{base_url}/auth/sign-in",
        json={"email": settings.admin_email, "password": settings.admin_password},
    )

    cookies = sorted(response.raw.headers.getlist("set-cookie"))
    assert [c.split("=")[0] for c in cookies] == ["access_token", "refresh_token"]
    for cookie in cookies:
        assert cookie.endswith("; HttpOnly; Path=/; SameSite=lax")


@pytest.mark.parametrize("header", ["Basic abc", "Token abc"])
def test_Bearer以外の認証方式はInvalid_authentication_credentials(base_url, header):
    response = requests.get(
        f"{base_url}/auth/sign-in-from-token",
        params={"usecase": "app1"},
        headers={"Authorization": header},
    )

    assert response.status_code == 403
    assert response.json() == {"detail": "Invalid authentication credentials"}


@pytest.mark.parametrize("header", [None, "Bearer", "Bearer "])
def test_Bearerの値がなければNot_authenticated(base_url, header):
    headers = {"Authorization": header} if header is not None else {}
    response = requests.post(f"{base_url}/tokens/refresh", json={"usecase": "app1"}, headers=headers)

    assert response.status_code == 403
    assert response.json() == {"detail": "Not authenticated"}


DATETIME = re.compile(r"^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d(\.\d{6})?Z$")


def test_日時の書き方(base_url, api, user1):
    """pydantic の書き方: UTC は Z、マイクロ秒は 0 でなければ 6 桁。"""
    su = api.create_system_user(user1)
    key = api.create_access_key(user1, su["id"], expires_in=1, expires_in_unit="day")
    for value in [su["created_at"], su["updated_at"], key["created_at"], key["expired_at"]]:
        assert DATETIME.match(value), value

    assert user1.session.post(f"{base_url}/tokens", json={"usecase": "app1"}).status_code == 200
    [session] = user1.session.get(f"{base_url}/tokens/my").json()
    # リフレッシュセッションの期限は、トークンの exp と同じく秒まで
    assert re.match(r"^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ$", session["token_exp"]), session["token_exp"]
    assert DATETIME.match(session["updated_at"]), session["updated_at"]
