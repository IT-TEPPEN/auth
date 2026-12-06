import requests


def test_正常系_ヘルスチェックが200を返す(base_url):
    response = requests.get(f"{base_url}/health-check")

    assert response.status_code == 200


def test_正常系_管理者でサインインできる(admin):
    assert admin.id >= 1
    assert admin.is_admin is True


def test_正常系_一般ユーザーをAPIだけで準備できる(user1, user2):
    assert user1.id != user2.id
    assert user1.is_admin is False
