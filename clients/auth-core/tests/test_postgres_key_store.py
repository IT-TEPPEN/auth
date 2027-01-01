import os

import boto3
import psycopg
import psycopg2
import pytest
import sqlalchemy
from botocore.exceptions import ClientError
from botocore.stub import Stubber
from sqlalchemy.pool import QueuePool
from teppen_auth_core import postgres_key_store

URL = os.environ.get("TEST_POSTGRES_URL")
pytestmark = pytest.mark.skipif(URL is None, reason="TEST_POSTGRES_URL is not set")

APP_ID = "app-3Fq9LmT2"
KEY = {"KeyId": "alias/myapp", "EncryptionContext": {"app_id": APP_ID}}
ONE, TWO = b"\x00sealed one\xff", b"\x00sealed two\xff"


@pytest.fixture(params=["psycopg", "psycopg2", "sqlalchemy"])
def connect(request):
    with psycopg.connect(URL) as db:
        db.execute("DROP TABLE IF EXISTS app_keys")
        db.execute("CREATE TABLE app_keys (app_id text PRIMARY KEY, ciphertext bytea NOT NULL)")
    if request.param == "psycopg":
        yield lambda: psycopg.connect(URL)
    elif request.param == "psycopg2":
        yield lambda: psycopg2.connect(URL)
    else:
        # One connection: a second use hangs unless the first gave it back.
        url = sqlalchemy.make_url(URL).set(drivername="postgresql+psycopg")
        engine = sqlalchemy.create_engine(url, poolclass=QueuePool, pool_size=1, max_overflow=0, pool_timeout=5)
        yield engine.raw_connection
        engine.dispose()


@pytest.fixture
def client():
    return boto3.client("kms", region_name="ap-northeast-1", aws_access_key_id="test", aws_secret_access_key="test")


@pytest.fixture
def kms(client):
    with Stubber(client) as stubber:
        yield stubber
        stubber.assert_no_pending_responses()


@pytest.fixture
def store(connect, client):
    return postgres_key_store(connect, APP_ID, client, KEY["KeyId"])


def stored():
    with psycopg.connect(URL) as db:
        return db.execute("SELECT app_id, ciphertext FROM app_keys").fetchall()


def test_reads_none_before_the_first_write_and_then_the_last_text(kms, store):
    kms.add_response("encrypt", {"CiphertextBlob": ONE}, {**KEY, "Plaintext": "一".encode()})
    kms.add_response("encrypt", {"CiphertextBlob": TWO}, {**KEY, "Plaintext": "二".encode()})
    kms.add_response("decrypt", {"Plaintext": "二".encode()}, {**KEY, "CiphertextBlob": TWO})

    assert store.read() is None
    store.write("一")
    store.write("二")
    assert stored() == [(APP_ID, TWO)]
    assert store.read() == "二"


def test_stores_nothing_that_is_not_encrypted(kms, store):
    kms.add_client_error("encrypt", "AccessDeniedException")

    with pytest.raises(ClientError):
        store.write("one")
    assert stored() == []


def test_a_refusal_to_decrypt_is_not_a_missing_key(kms, store):
    kms.add_response("encrypt", {"CiphertextBlob": ONE})
    kms.add_client_error("decrypt", "AccessDeniedException")

    store.write("one")
    with pytest.raises(ClientError):
        store.read()
