import pytest
from teppen_auth_core import Admission, Person, SystemUser


@pytest.mark.parametrize(
    "kinds, scopes",
    [
        pytest.param([], [], id="nobody named"),
        pytest.param([], ["orders:read"], id="only scopes"),
        pytest.param([str], ["orders:read"], id="something else"),
        pytest.param([SystemUser], [], id="a system user without scopes"),
        pytest.param([Person, SystemUser], [], id="both without scopes"),
        pytest.param([Person], "orders:read", id="a string is no list"),
        pytest.param([Person], [""], id="an empty scope"),
    ],
)
def test_refuses_what_would_let_in_others_than_meant(kinds, scopes):
    with pytest.raises(TypeError):
        Admission.of(kinds, scopes)
