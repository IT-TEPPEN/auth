import os
import sqlite3
from contextlib import closing

from teppen_auth_core import SessionStore


def _run(statement, *values):
    with closing(sqlite3.connect(os.environ["SESSION_DB"], timeout=10)) as db, db:
        cursor = db.execute(statement, values)
        return cursor.fetchone(), cursor.rowcount


def read(key):
    row, _ = _run("SELECT value FROM app_sessions WHERE key = ?", key)
    return row and row[0]


def add(key, value, expires_at):
    _run("INSERT INTO app_sessions (key, value, expires_at) VALUES (?, ?, ?)", key, value, expires_at.timestamp())


def replace(key, old, new):
    _, changed = _run("UPDATE app_sessions SET value = ? WHERE key = ? AND value = ?", new, key, old)
    return changed == 1


def delete(key):
    _run("DELETE FROM app_sessions WHERE key = ?", key)


session_store = SessionStore(read=read, add=add, replace=replace, delete=delete)
