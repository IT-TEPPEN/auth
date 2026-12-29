import boto3
import pytest
from botocore.exceptions import ClientError
from botocore.stub import Stubber
from teppen_auth_core import aws_secrets_manager_key_store

SECRET = {"SecretId": "myapp/app-key"}


@pytest.fixture
def client():
    return boto3.client(
        "secretsmanager", region_name="ap-northeast-1", aws_access_key_id="test", aws_secret_access_key="test"
    )


@pytest.fixture
def aws(client):
    with Stubber(client) as stubber:
        yield stubber
        stubber.assert_no_pending_responses()


@pytest.fixture
def store(client):
    return aws_secrets_manager_key_store(client, SECRET["SecretId"])


def has(aws, text):
    aws.add_response("get_secret_value", {"SecretString": text}, SECRET)


def has_no_value(aws):
    aws.add_client_error("get_secret_value", "ResourceNotFoundException", expected_params=SECRET)


def test_reads_none_before_the_first_write_and_then_the_text(aws, store):
    has_no_value(aws)
    assert store.read() is None

    has(aws, "one")
    assert store.read() == "one"


def test_a_write_ends_when_the_text_can_be_read(aws, store):
    has_no_value(aws)
    aws.add_response("put_secret_value", {}, {**SECRET, "SecretString": "one"})
    has_no_value(aws)
    has(aws, "one")

    store.write("one")


def test_a_refusal_is_not_a_missing_key(aws, store):
    aws.add_client_error("get_secret_value", "AccessDeniedException", expected_params=SECRET)

    with pytest.raises(ClientError):
        store.read()


def test_does_not_make_the_secret(aws, store):
    has_no_value(aws)
    aws.add_client_error("put_secret_value", "ResourceNotFoundException")

    with pytest.raises(ClientError):
        store.write("one")
