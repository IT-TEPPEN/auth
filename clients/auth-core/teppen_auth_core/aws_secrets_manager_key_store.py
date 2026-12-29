import time
from typing import Any, Optional

from .key_store import KeyStore

_VISIBLE_WITHIN_SECONDS = 5
_LOOK_AGAIN_AFTER_SECONDS = 0.2


def aws_secrets_manager_key_store(client: Any, secret_id: str) -> KeyStore:
    """A secret of AWS Secrets Manager that exists already, with or without a value.

    client is boto3.client("secretsmanager").
    """

    def read() -> Optional[str]:
        try:
            return client.get_secret_value(SecretId=secret_id).get("SecretString")
        except client.exceptions.ResourceNotFoundException:  # also a secret without a value
            return None

    def write(text: str) -> None:
        before = read()
        client.put_secret_value(SecretId=secret_id, SecretString=text)
        # Secrets Manager is eventually consistent: a new key read as missing would be made again.
        deadline = time.monotonic() + _VISIBLE_WITHIN_SECONDS
        while read() == before and time.monotonic() < deadline:
            time.sleep(_LOOK_AGAIN_AFTER_SECONDS)

    return KeyStore(read=read, write=write)
