"""標準形式の署名の鍵の管理者の API（/api/v3/signing-keys。ADR-021）。"""

import pytest

PROBLEM_JSON = "application/problem+json"
STATES = {"next", "signing", "verify_only", "retired", "revoked"}
FIELDS = {"kid", "purpose", "state", "published_at", "signing_from", "signing_until", "retires_at", "revoked_at"}


@pytest.fixture
def v3_url(stack):
    return f"{stack.api_url}/api/v3"


def _problem(response, status, code):
    assert response.status_code == status
    assert response.headers["content-type"] == PROBLEM_JSON
    body = response.json()
    assert body["status"] == status
    assert body["code"] == code
    return body


def test_正常系_管理者は鍵の一覧を見られる(v3_url, admin):
    response = admin.session.get(f"{v3_url}/signing-keys")

    assert response.status_code == 200
    items = response.json()["items"]
    # Keys exist only where the standard format is configured (ISSUER_URL and a master key).
    assert isinstance(items, list)
    for item in items:
        assert set(item) == FIELDS
        assert item["state"] in STATES


def test_異常系_一般ユーザーは鍵の一覧を見られず断ったことが残る(v3_url, admin, user1):
    _problem(user1.session.get(f"{v3_url}/signing-keys"), 403, "USK001")

    events = admin.session.get(
        f"{v3_url}/audit-events",
        params={"action": "signing_keys:list", "actor_id": user1.id},
    ).json()["items"]
    assert [(e["result"], e["reason"]) for e in events] == [("denied", "not_allowed")]


def test_異常系_未サインインでは鍵の一覧を見られない(v3_url, anonymous):
    _problem(anonymous.get(f"{v3_url}/signing-keys"), 401, "UTK102")
