import json
import sys
from types import ModuleType

import pytest

import fastauth.__main__
from fastauth import KeyStore
from fastauth.__main__ import main


@pytest.fixture
def run(auth_app, stored, monkeypatch, capsys):
    batch = ModuleType("batch_keys")
    batch.key_store = KeyStore(read=lambda: stored["text"], write=lambda t: stored.update(text=t))
    batch.other = "x"
    monkeypatch.setitem(sys.modules, "batch_keys", batch)

    def run(command, target="batch_keys:key_store"):
        code = main([command, target])
        captured = capsys.readouterr()
        assert "PRIVATE KEY" not in captured.out + captured.err
        return code, captured.out, captured.err

    return run


def test_the_key_to_paste_is_approved(run, auth_app):
    code, out, err = run("public-key")
    jwk = json.loads(out)  # nothing else, so that it can be piped
    assert code == 0 and set(jwk) == {"kty", "crv", "x", "y"}
    assert "https://auth.example.com/apps/app-a1b2c3d4" in err
    assert run("public-key")[1] == out

    for status, says in (("unknown", "承認前"), ("requested", "承認待ち"), ("rejected", "断りました"), ("expired", "期限")):
        auth_app.set(jwk, status)
        code, text, _ = run("status")
        assert code == 1 and says in text

    auth_app.set(jwk, "approved")
    for _ in range(2):  # as the next key, and then as the approved one
        code, text, _ = run("status")
        assert code == 0 and "承認済み" in text


def test_the_approved_key_is_used_while_another_waits(run, auth_app):
    auth_app.set(json.loads(run("public-key")[1]), "approved")
    run("status")
    auth_app.set(json.loads(run("public-key")[1]), "requested")

    code, text, _ = run("status")

    assert code == 0 and "承認済み" in text and "承認待ち" in text


def test_an_auth_app_that_is_down_is_not_an_answer(run, auth_app):
    run("public-key")
    auth_app.down = True

    code, out, err = run("status")

    assert (code, out) == (2, "") and "確かめられませんでした" in err


@pytest.mark.parametrize("target", ["batch_keys", "batch_keys:none", "batch_keys:other", "no_such_module:key_store"])
def test_says_what_is_wrong_with_the_key_store(run, target, capsys):
    with pytest.raises(SystemExit) as e:
        run("status", target)

    assert e.value.code == 2 and target.split(":")[0] in capsys.readouterr().err


def test_needs_the_settings(run, monkeypatch):
    monkeypatch.setattr(fastauth.__main__, "AUTH_APP_ID", None)
    with pytest.raises(SystemExit):
        run("status")
