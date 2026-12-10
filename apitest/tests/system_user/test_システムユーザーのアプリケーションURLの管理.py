import pytest

from support.helpers import URL_1, URL_2


def _urls(session, base_url_v2, sysuser_id):
    res = session.get(f"{base_url_v2}/system-users/{sysuser_id}")
    assert res.status_code == 200
    return res.json()["application_urls"]


def test_正常系_アプリケーションURLの追加(base_url_v2, admin, sysuser1):
    response = admin.session.post(
        f"{base_url_v2}/system-users/{sysuser1.id}/application-urls",
        json={"application_urls": ["https://new-example.com"]},
    )

    assert response.status_code == 200
    assert set(_urls(admin.session, base_url_v2, sysuser1.id)) == {
        URL_1,
        URL_2,
        "https://new-example.com",
    }


def test_正常系_アプリケーションURLの削除(base_url_v2, admin, sysuser1):
    response = admin.session.delete(
        f"{base_url_v2}/system-users/{sysuser1.id}/application-urls",
        json={"application_urls": [URL_1]},
    )

    assert response.status_code == 200
    assert _urls(admin.session, base_url_v2, sysuser1.id) == [URL_2]


def test_正常系_所有者はアプリケーションURLを追加できる(base_url_v2, user1, sysuser1):
    response = user1.session.post(
        f"{base_url_v2}/system-users/{sysuser1.id}/application-urls",
        json={"application_urls": ["https://owner-added.example.com"]},
    )

    assert response.status_code == 200
    assert "https://owner-added.example.com" in _urls(user1.session, base_url_v2, sysuser1.id)


def test_正常系_既存のアプリケーションURLを追加時は変化なし(base_url_v2, admin, sysuser1):
    response = admin.session.post(
        f"{base_url_v2}/system-users/{sysuser1.id}/application-urls",
        json={"application_urls": [URL_1]},
    )

    assert response.status_code == 200
    assert sorted(_urls(admin.session, base_url_v2, sysuser1.id)) == sorted([URL_1, URL_2])


def test_正常系_存在しないアプリケーションURLの削除は変化なし(base_url_v2, admin, sysuser1):
    response = admin.session.delete(
        f"{base_url_v2}/system-users/{sysuser1.id}/application-urls",
        json={"application_urls": ["https://nonexistent-url.com"]},
    )

    assert response.status_code == 200
    assert sorted(_urls(admin.session, base_url_v2, sysuser1.id)) == sorted([URL_1, URL_2])


@pytest.mark.skip(reason="URLの形式チェックは行わない仕様")
def test_異常系_無効なアプリケーションURLの追加(base_url_v2, admin, sysuser1):
    response = admin.session.post(
        f"{base_url_v2}/system-users/{sysuser1.id}/application-urls",
        json={"application_urls": ["invalid-url"]},
    )

    assert response.status_code == 400


def test_異常系_存在しないユーザーのアプリケーションURL更新(base_url_v2, admin):
    response = admin.session.post(
        f"{base_url_v2}/system-users/sysuser-99999999/application-urls",
        json={"application_urls": ["https://example.com"]},
    )

    assert response.status_code == 404
    assert response.json() == {"detail": "[USU004] 指定されたIDのシステムユーザは存在しません。"}


@pytest.mark.parametrize("method", ["post", "delete"])
def test_異常系_オーナーもしくは管理者以外はアプリケーションURLを変更できない(
    base_url_v2, user2, sysuser1, method
):
    response = getattr(user2.session, method)(
        f"{base_url_v2}/system-users/{sysuser1.id}/application-urls",
        json={"application_urls": [URL_1]},
    )

    assert response.status_code == 403
    assert response.json() == {"detail": "[USU309] システムユーザの更新は許可されていません。"}


def test_異常系_存在しないシステムユーザーのアプリケーションURLは削除できない(base_url_v2, admin):
    response = admin.session.delete(
        f"{base_url_v2}/system-users/sysuser-99999999/application-urls",
        json={"application_urls": ["https://example.com"]},
    )

    assert response.status_code == 404
    assert response.json() == {"detail": "[USU004] 指定されたIDのシステムユーザは存在しません。"}


@pytest.mark.parametrize("method", ["post", "delete"])
def test_異常系_未サインインではアプリケーションURLを変更できない(base_url_v2, anonymous, sysuser1, method):
    response = getattr(anonymous, method)(
        f"{base_url_v2}/system-users/{sysuser1.id}/application-urls",
        json={"application_urls": [URL_1]},
    )

    assert response.status_code == 401
    assert response.json() == {"detail": "[UTK102] トークンがありません。"}
