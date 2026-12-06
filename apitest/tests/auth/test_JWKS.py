import jwt
import requests


def test_正常系_JWKSでRS256の公開鍵を取得できる(base_url, user1):
    # 鍵は最初のトークン発行時に作られるため、user1 のサインイン後に取得する
    response = requests.get(f"{base_url}/tokens/jwks")

    assert response.status_code == 200
    keys = response.json()["keys"]
    assert keys
    for key in keys:
        assert key["kty"] == "RSA"
        assert key["alg"] == "RS256"
        assert key["use"] == "sig"
        assert key["kid"]
        assert key["n"]
        assert key["e"]
        # 公開鍵だけを返し、秘密鍵の要素を含まないこと
        assert not {"d", "p", "q", "dp", "dq", "qi"} & set(key)


def test_正常系_ユーザーのアクセストークンをJWKSで検証できる(base_url, settings, user1):
    token = user1.session.cookies.get("access_token")
    jwks = jwt.PyJWKClient(f"{base_url}/tokens/jwks")

    signing_key = jwks.get_signing_key_from_jwt(token)
    header = jwt.get_unverified_header(token)
    payload = jwt.decode(
        token,
        signing_key.key,
        algorithms=["RS256"],
        options={"verify_aud": False},
    )

    assert header["alg"] == "RS256"
    assert payload["iss"] == settings.jwt_iss
    assert payload["id"] == user1.id


def test_異常系_署名を改ざんしたアクセストークンは拒否される(base_url, user1):
    token = user1.session.cookies.get("access_token")
    head, body, sig = token.split(".")
    tampered = ".".join([head, body, sig[:-4] + ("AAAA" if sig[-4:] != "AAAA" else "BBBB")])
    session = requests.Session()
    session.cookies.set("access_token", tampered)
    session.cookies.set("refresh_token", "invalid")

    response = session.get(f"{base_url}/auth/sign-in")

    assert response.status_code in (400, 401)
