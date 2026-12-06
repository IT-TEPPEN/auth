import re

import pytest
import requests

from support.api import AuthApi, TestUser
from support.stack import TARGET_IMAGE, AuthStack


_running_stack: AuthStack | None = None


@pytest.fixture(scope="session")
def stack():
    """テスト全体で1回だけ、DB・メールサーバー・API を起動する。"""
    global _running_stack
    s = AuthStack().start()
    _running_stack = s
    yield s
    _running_stack = None
    s.stop()


@pytest.fixture(scope="session")
def settings(stack):
    return stack.settings


@pytest.fixture(scope="session")
def base_url(stack):
    return f"{stack.api_url}/api"


@pytest.fixture(scope="session")
def base_url_v2(base_url):
    return f"{base_url}/v2"


@pytest.fixture(scope="session")
def mailbox(stack):
    return stack.mailbox


@pytest.fixture(scope="session")
def api(base_url, mailbox):
    return AuthApi(base_url, mailbox)


@pytest.fixture
def admin(api, settings) -> TestUser:
    """起動時に作られる管理者でサインインした状態。"""
    user = api.sign_in(settings.admin_email, settings.admin_password)
    assert user.is_admin
    yield user
    user.session.close()


@pytest.fixture
def new_user(api, admin):
    """呼ぶたびに新しい一般ユーザーを作り、サインインした状態で返す。

    テストごとに別のユーザーを使うので、テスト同士がデータを共有しない。
    """
    users: list[TestUser] = []

    def factory(**kwargs) -> TestUser:
        user = api.new_user(admin, **kwargs)
        users.append(user)
        return user

    yield factory
    for u in users:
        u.session.close()


@pytest.fixture
def user1(new_user) -> TestUser:
    return new_user()


@pytest.fixture
def user2(new_user) -> TestUser:
    return new_user()


@pytest.fixture
def anonymous():
    """サインインしていないクライアント。"""
    sess = requests.Session()
    yield sess
    sess.close()


@pytest.hookimpl(wrapper=True)
def pytest_runtest_makereport(item, call):
    """失敗したテストには、原因を追いやすいよう API のログの末尾を添付する。"""
    report = yield
    if report.failed and _running_stack is not None:
        report.sections.append(("api logs (tail)", _running_stack.api_logs()[-5000:]))
    return report


def _target_version() -> tuple[int, ...] | None:
    """TARGET_IMAGE のタグがバージョン番号（例: 0.0.14）ならそれを返す。

    ソースからビルドしたイメージ（auth:local など）は None（最新扱い）。
    """
    match = re.search(r":v?(\d+(?:\.\d+)*)$", TARGET_IMAGE)
    return tuple(int(x) for x in match.group(1).split(".")) if match else None


def pytest_collection_modifyitems(items):
    """known_bug / fixed_in を付けたテストを strict な xfail にする。

    - known_bug("内容"): まだ直っていない不具合。常に xfail。
    - fixed_in("0.0.15", "内容"): そのバージョンで直した不具合。
      それより古い公開イメージを対象にするときだけ xfail。

    strict なので、直ったのにマークが残っていると XPASS(strict) で失敗して気づける。
    """
    version = _target_version()
    for item in items:
        marker = item.get_closest_marker("known_bug")
        if marker:
            reason = marker.args[0] if marker.args else "既知の不具合"
            item.add_marker(pytest.mark.xfail(reason=f"既知の不具合: {reason}", strict=True))

        marker = item.get_closest_marker("fixed_in")
        if marker and version is not None:
            fixed = tuple(int(x) for x in marker.args[0].split("."))
            if version < fixed:
                reason = marker.args[1] if len(marker.args) > 1 else "不具合"
                item.add_marker(
                    pytest.mark.xfail(
                        reason=f"{marker.args[0]} で修正済みの不具合: {reason}", strict=True
                    )
                )
