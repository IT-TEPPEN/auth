import stat

from fastauth import file_key_store


def test_reads_none_before_the_first_write_and_then_the_last_text(tmp_path):
    store = file_key_store(tmp_path / "secret" / "key.json")

    assert store.read() is None
    store.write("one")
    store.write("two")
    assert store.read() == "two"


def test_only_the_owner_reads_the_file_and_git_ignores_it(tmp_path):
    path = tmp_path / "secret" / "key.json"
    file_key_store(path).write("secret")

    assert stat.S_IMODE(path.stat().st_mode) == 0o600
    assert (path.parent / ".gitignore").read_text() == "*\n"
    assert sorted(p.name for p in path.parent.iterdir()) == [".gitignore", "key.json"]


def test_leaves_a_directory_that_exists_as_it_is(tmp_path):
    file_key_store(tmp_path / "key.json").write("secret")

    assert [p.name for p in tmp_path.iterdir()] == ["key.json"]
