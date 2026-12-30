from contextlib import closing
from typing import Any, Callable, Optional

from .key_store import KeyStore


def postgres_key_store(connect: Callable[[], Any], app_id: str, kms: Any, kms_key_id: str) -> KeyStore:
    """The row of app_id in the table app_keys (app_id text PRIMARY KEY, ciphertext bytea NOT NULL).

    connect returns a connection of psycopg, psycopg2 or SQLAlchemy's raw_connection, which is closed
    after each use. kms is boto3.client("kms"), and kms_key_id a symmetric key of the app's own.
    """
    # A row copied to another app_id cannot be decrypted.
    key = {"KeyId": kms_key_id, "EncryptionContext": {"app_id": app_id}}

    def read() -> Optional[str]:
        with closing(connect()) as connection, closing(connection.cursor()) as cursor:
            cursor.execute("SELECT ciphertext FROM app_keys WHERE app_id = %s", (app_id,))
            row = cursor.fetchone()
        return None if row is None else kms.decrypt(CiphertextBlob=bytes(row[0]), **key)["Plaintext"].decode()

    def write(text: str) -> None:
        ciphertext = kms.encrypt(Plaintext=text.encode(), **key)["CiphertextBlob"]
        with closing(connect()) as connection:
            with closing(connection.cursor()) as cursor:
                cursor.execute(
                    "INSERT INTO app_keys (app_id, ciphertext) VALUES (%s, %s)"
                    " ON CONFLICT (app_id) DO UPDATE SET ciphertext = EXCLUDED.ciphertext",
                    (app_id, ciphertext),
                )
            connection.commit()

    return KeyStore(read=read, write=write)
