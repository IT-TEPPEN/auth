"""/api/v2/tokens と /api/v2/temporary-tokens の検証。"""

import time
from datetime import datetime, timedelta, timezone

import jwt
import pytest
import requests


@pytest.fixture
def jwks_client(base_url):
    return jwt.PyJWKClient(f"{base_url}/tokens/jwks")


def _decode_access_token(jwks_client, token, audience):
    key = jwks_client.get_signing_key_from_jwt(token)
    return jwt.decode(token, key.key, algorithms=["RS256"], audience=audience)


def _assert_time_near(ts, expected, tolerance=timedelta(minutes=1)):
    actual = datetime.fromtimestamp(ts, timezone.utc)
    assert abs(actual - expected) < tolerance, f"{actual} は {expected} の前後 {tolerance} にない"


def _issue_by_access_key(anonymous, base_url_v2, access_key):
    return anonymous.post(
        f"{base_url_v2}/tokens",
        json={"grant_type": "access_key"},
        headers={"Authorization": f"Basic {access_key}"},
    )


def _refresh(anonymous, base_url_v2, refresh_token):
    return anonymous.post(
        f"{base_url_v2}/tokens",
        json={"grant_type": "refresh_token"},
        headers={"Authorization": f"Bearer {refresh_token}"},
    )


def test_正常系_アクセスキーでトークンを生成しリフレッシュできる(
    base_url_v2, anonymous, settings, sysuser1, jwks_client
):
    now = datetime.now(timezone.utc)
    access_minutes = settings.access_token_limit_minutes
    refresh_minutes = settings.refresh_token_limit_minutes

    # ---- アクセスキーで発行 ----
    response = _issue_by_access_key(anonymous, base_url_v2, sysuser1.key_active["access_key"])

    assert response.status_code == 201
    body = response.json()
    assert body["token_type"] == "Bearer"
    assert "expires_in" in body

    access1 = _decode_access_token(
        jwks_client, body["access_token"], audience=sysuser1.application_urls
    )
    assert access1["jti"]
    assert access1["user_type"] == "system_user"
    assert access1["token_type"] == "access_token"
    assert access1["sub"] == sysuser1.id
    assert access1["name"] == sysuser1.username
    assert access1["owner_id"] == sysuser1.owner_id
    assert access1["iss"] == settings.jwt_iss
    assert access1["aud"] == sysuser1.application_urls
    _assert_time_near(access1["iat"], now)
    _assert_time_near(access1["exp"], now + timedelta(minutes=access_minutes))

    refresh1 = jwt.decode(body["refresh_token"], options={"verify_signature": False})
    assert refresh1["jti"]
    assert refresh1["user_type"] == "system_user"
    assert refresh1["token_type"] == "refresh_token"
    assert refresh1["sub"] == sysuser1.id
    assert refresh1["iss"] == settings.jwt_iss
    _assert_time_near(refresh1["iat"], now)
    _assert_time_near(refresh1["exp"], now + timedelta(minutes=refresh_minutes))

    # iat が秒単位なので、1秒以上あけてからリフレッシュする
    time.sleep(1.1)

    # ---- リフレッシュトークンで再発行 ----
    response = _refresh(anonymous, base_url_v2, body["refresh_token"])

    assert response.status_code == 201
    body2 = response.json()
    assert body2["token_type"] == "Bearer"
    assert body2["expires_in"] == 300  # 実装の現状の値（アクセストークンの有効期限とは一致しない）

    access2 = _decode_access_token(
        jwks_client, body2["access_token"], audience=sysuser1.application_urls
    )
    assert access2["jti"] != access1["jti"]
    assert access2["sub"] == sysuser1.id
    assert access2["iat"] > access1["iat"]
    assert access2["exp"] > access1["exp"]

    refresh2 = jwt.decode(body2["refresh_token"], options={"verify_signature": False})
    assert refresh2["token_type"] == "refresh_token"
    assert refresh2["sub"] == sysuser1.id


def test_異常系_無効化したアクセスキーではトークンを生成できない(
    base_url_v2, anonymous, inactive_key
):
    response = _issue_by_access_key(anonymous, base_url_v2, inactive_key["access_key"])

    assert response.status_code == 400
    assert response.json()["detail"] == "[USU203] 指定されたアクセスキーは無効です"


def test_異常系_存在しないアクセスキーではトークンを生成できない(base_url_v2, anonymous):
    response = _issue_by_access_key(anonymous, base_url_v2, "INVALID-ACCESS-KEY")

    assert response.status_code == 400
    assert response.json()["detail"] == "[USU203] 指定されたアクセスキーは無効です"


def test_異常系_期限切れのアクセスキーではトークンを生成できない(
    api, base_url_v2, anonymous, user1, sysuser1
):
    key = api.create_access_key(user1, sysuser1.id, expires_in=1, expires_in_unit="second")
    time.sleep(2)

    response = _issue_by_access_key(anonymous, base_url_v2, key["access_key"])

    assert response.status_code == 400
    assert response.json()["detail"] == "[USU203] 指定されたアクセスキーは無効です"


def test_異常系_アプリケーションURLのないシステムユーザーはトークンを生成できない(
    api, base_url_v2, anonymous, user1, sysuser_without_keys
):
    key = api.create_access_key(user1, sysuser_without_keys["id"])

    response = _issue_by_access_key(anonymous, base_url_v2, key["access_key"])

    assert response.status_code == 400
    assert response.json()["detail"].startswith("[UTK503]")


def test_異常系_不正なgrant_typeは拒否される(base_url_v2, anonymous, sysuser1):
    response = anonymous.post(
        f"{base_url_v2}/tokens",
        json={"grant_type": "password"},
        headers={"Authorization": f"Basic {sysuser1.key_active['access_key']}"},
    )

    assert response.status_code == 400
    assert response.json()["detail"] == "Invalid grant_type"


def test_異常系_アクセスキーをBearerで渡すと拒否される(base_url_v2, anonymous, sysuser1):
    response = anonymous.post(
        f"{base_url_v2}/tokens",
        json={"grant_type": "access_key"},
        headers={"Authorization": f"Bearer {sysuser1.key_active['access_key']}"},
    )

    assert response.status_code == 400
    assert response.json()["detail"] == "Invalid Authorization header format"


def test_異常系_改ざんしたリフレッシュトークンでは再発行できない(
    base_url_v2, anonymous, sysuser1
):
    body = _issue_by_access_key(anonymous, base_url_v2, sysuser1.key_active["access_key"]).json()
    tampered = body["refresh_token"][:-4] + "AAAA"

    response = _refresh(anonymous, base_url_v2, tampered)

    assert response.status_code in (400, 401)


def test_異常系_アクセストークンをリフレッシュに使うと拒否される(
    base_url_v2, anonymous, sysuser1
):
    body = _issue_by_access_key(anonymous, base_url_v2, sysuser1.key_active["access_key"]).json()

    response = _refresh(anonymous, base_url_v2, body["access_token"])

    assert response.status_code in (400, 401)


# ---- 一時トークン ---------------------------------------------------------


def test_正常系_アクセスキーで一時トークンを発行できる(base_url_v2, anonymous, sysuser1):
    response = anonymous.post(
        f"{base_url_v2}/temporary-tokens",
        headers={"Authorization": f"Basic {sysuser1.key_active['access_key']}"},
    )

    assert response.status_code == 201
    assert response.json()["temporary_token"]


def test_異常系_アクセスキーを付与せずに一時トークンを発行できない(base_url_v2, anonymous):
    response = anonymous.post(f"{base_url_v2}/temporary-tokens")

    assert response.status_code == 401
    assert response.json()["detail"] == "Authorization header or access token cookie is required"


def test_異常系_存在しないアクセスキーで一時トークンを発行できない(base_url_v2, anonymous):
    response = anonymous.post(
        f"{base_url_v2}/temporary-tokens",
        headers={"Authorization": "Basic INVALID-ACCESS-KEY"},
    )

    assert response.status_code == 400
    assert response.json()["detail"] == "[USU203] 指定されたアクセスキーは無効です"


def test_異常系_無効化したアクセスキーで一時トークンを発行できない(base_url_v2, anonymous, inactive_key):
    response = anonymous.post(
        f"{base_url_v2}/temporary-tokens",
        headers={"Authorization": f"Basic {inactive_key['access_key']}"},
    )

    assert response.status_code == 400
    assert response.json()["detail"] == "[USU203] 指定されたアクセスキーは無効です"


def test_異常系_期限切れのアクセスキーで一時トークンを発行できない(api, base_url_v2, anonymous, user1, sysuser1):
    key = api.create_access_key(user1, sysuser1.id, expires_in=1, expires_in_unit="second")
    time.sleep(2)

    response = anonymous.post(
        f"{base_url_v2}/temporary-tokens",
        headers={"Authorization": f"Basic {key['access_key']}"},
    )

    assert response.status_code == 400
    assert response.json()["detail"] == "[USU203] 指定されたアクセスキーは無効です"


def test_異常系_Authorizationがないとトークンを生成できない(base_url_v2, anonymous):
    response = anonymous.post(f"{base_url_v2}/tokens", json={"grant_type": "access_key"})

    assert response.status_code == 403
    assert response.json() == {"detail": "Not authenticated"}


def test_異常系_grant_typeがないと422(base_url_v2, anonymous, sysuser1):
    response = anonymous.post(
        f"{base_url_v2}/tokens",
        json={},
        headers={"Authorization": f"Basic {sysuser1.key_active['access_key']}"},
    )

    assert response.status_code == 422
    assert response.json()["detail"][0]["loc"] == ["body", "grant_type"]


@pytest.mark.skip(reason="一般ユーザーの一時トークン発行は未実装（元のテストでも skip）")
def test_正常系_一般ユーザーのアクセストークンで一時トークンを発行できる(base_url_v2, user1):
    response = user1.session.post(f"{base_url_v2}/temporary-tokens")

    assert response.status_code == 201
    assert response.json()["temporary_token"]


def test_異常系_システムユーザーのアクセストークンをCookieに入れてもユーザーとして通らない(
    api, base_url, base_url_v2, anonymous, user1
):
    """宛先が authentication のトークンでも、ユーザーの ID がないので断る（ADR-019）。"""
    su = api.create_system_user(user1, application_urls=["authentication"])
    key = api.create_access_key(user1, su["id"])
    issued = _issue_by_access_key(anonymous, base_url_v2, key["access_key"]).json()
    session = requests.Session()
    session.cookies.set("access_token", issued["access_token"])
    session.cookies.set("refresh_token", issued["refresh_token"])

    for response in [session.get(f"{base_url}/auth/sign-in"), session.get(f"{base_url_v2}/system-users")]:
        assert response.status_code == 401
        assert response.json() == {"detail": "[UTK201] Access Tokenが不正です。"}
