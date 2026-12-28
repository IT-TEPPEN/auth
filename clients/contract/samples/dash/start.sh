#!/bin/sh
cd "$(dirname "$0")" || exit
export PYTHONPATH=../python
exec python -m gunicorn app:server --bind "127.0.0.1:$PORT" --threads 16 --log-level warning
