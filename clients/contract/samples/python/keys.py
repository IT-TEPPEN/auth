import os

from teppen_auth_core import file_key_store

key_store = file_key_store(os.environ["KEY_FILE"])
