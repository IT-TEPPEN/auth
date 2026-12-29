#!/bin/sh
cd "$(dirname "$0")" || exit
export PYTHONPATH=../python JWKS_ENDPOINT="$AUTH_ISSUER_URL/api/tokens/jwks" AUTH_SESSION_STORE=sessions:session_store
export AUTH_OTHER_APIS=apis:other_apis AUTH_KEY_STORE=keys:key_store
exec python -m uvicorn app:app --host 127.0.0.1 --port "$PORT" --log-level warning
