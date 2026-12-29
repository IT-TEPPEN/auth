from contextlib import closing
from typing import Any, Callable, Optional

from .key_store import KeyStore


def postgres_key_store(connect: Callable[[], Any], app_id: str) -> KeyStore:
    """The row of app_id in the table app_keys (app_id text PRIMARY KEY, value text NOT NULL).

    connect returns a connection of psycopg, psycopg2 or SQLAlchemy's raw_connection, which is closed
    after each use.
    """

    def read() -> Optional[str]:
        with closing(connect()) as connection, closing(connection.cursor()) as cursor:
            cursor.execute("SELECT value FROM app_keys WHERE app_id = %s", (app_id,))
            row = cursor.fetchone()
            return None if row is None else row[0]

    def write(text: str) -> None:
        with closing(connect()) as connection:
            with closing(connection.cursor()) as cursor:
                cursor.execute(
                    "INSERT INTO app_keys (app_id, value) VALUES (%s, %s)"
                    " ON CONFLICT (app_id) DO UPDATE SET value = EXCLUDED.value",
                    (app_id, text),
                )
            connection.commit()

    return KeyStore(read=read, write=write)
