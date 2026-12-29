import os

import psycopg
import psycopg2
import pytest
import sqlalchemy
from sqlalchemy.pool import QueuePool
from teppen_auth_core import postgres_key_store

URL = os.environ.get("TEST_POSTGRES_URL")
pytestmark = pytest.mark.skipif(URL is None, reason="TEST_POSTGRES_URL is not set")


@pytest.fixture(params=["psycopg", "psycopg2", "sqlalchemy"])
def connect(request):
    with psycopg.connect(URL) as db:
        db.execute("DROP TABLE IF EXISTS app_keys")
        db.execute("CREATE TABLE app_keys (app_id text PRIMARY KEY, value text NOT NULL)")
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


def test_reads_none_before_the_first_write_and_then_the_last_text(connect):
    store = postgres_key_store(connect, "app-3Fq9LmT2")

    assert store.read() is None
    store.write("one")
    store.write("two")
    assert store.read() == "two"


def test_keeps_the_keys_of_each_app_apart(connect):
    postgres_key_store(connect, "app-3Fq9LmT2").write("one")
    postgres_key_store(connect, "app-other000").write("two")

    assert postgres_key_store(connect, "app-3Fq9LmT2").read() == "one"
