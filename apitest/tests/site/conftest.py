import pytest

from support.fake_site import FakeSite


@pytest.fixture(scope="session")
def fake_site(stack):
    site = FakeSite(stack.network).start()
    yield site
    site.stop()
