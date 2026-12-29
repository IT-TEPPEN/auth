package teppenauth

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// How the auth app approves a key is tested through the frameworks in clients/contract.

func keysAt(path, appID string) *appKeyRepository {
	return &appKeyRepository{appID: appID, store: FileKeyStore(path)}
}

func must[T any](t *testing.T) func(T, error) T {
	return func(value T, err error) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
}

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestGoesOnWithTheSameKeyAfterARestart(t *testing.T) {
	ctx, path := context.Background(), filepath.Join(t.TempDir(), "secret", "app-key.json")
	check(t, keysAt(path, "app-a").makeNext(ctx))
	next := must[*appKey](t)(keysAt(path, "app-a").findNext(ctx))
	check(t, keysAt(path, "app-a").makeNext(ctx))
	if !next.is(must[*appKey](t)(keysAt(path, "app-a").findNext(ctx))) {
		t.Error("another key is next")
	}

	check(t, keysAt(path, "app-a").approveNext(ctx, next))

	keys := must[appKeys](t)(keysAt(path, "app-a").find(ctx))
	if !next.is(keys.approved) || keys.next != nil {
		t.Errorf("keys = %+v", keys)
	}
}

func TestApprovesNoOtherKeyThanTheNextOne(t *testing.T) {
	ctx, keys := context.Background(), keysAt(filepath.Join(t.TempDir(), "app-key.json"), "app-a")
	check(t, keys.makeNext(ctx))
	first := must[*appKey](t)(keys.findNext(ctx))
	check(t, keys.approveNext(ctx, first))
	check(t, keys.makeNext(ctx))

	check(t, keys.approveNext(ctx, first))

	if must[appKeys](t)(keys.find(ctx)).next == nil {
		t.Error("the next key is approved")
	}
}

func TestKeepsTheKeyToTheOwnerOfTheFileAndOutOfTheRepository(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "secret")
	path := filepath.Join(directory, "app-key.json")
	check(t, keysAt(path, "app-a").makeNext(context.Background()))

	if mode := must[os.FileInfo](t)(os.Stat(path)).Mode().Perm(); mode != 0o600 {
		t.Errorf("mode = %o", mode)
	}
	if files := must[[]os.DirEntry](t)(os.ReadDir(directory)); len(files) != 2 {
		t.Errorf("files = %v", files)
	}
	if ignored := must[[]byte](t)(os.ReadFile(filepath.Join(directory, ".gitignore"))); string(ignored) != "*\n" {
		t.Errorf(".gitignore = %q", ignored)
	}
}

func TestHasNoKeyWhereItCannotBeReadAndDoesNotLogIt(t *testing.T) {
	ctx, path := context.Background(), filepath.Join(t.TempDir(), "app-key.json")
	var log bytes.Buffer
	before := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&log, nil)))
	t.Cleanup(func() { slog.SetDefault(before) })
	check(t, FileKeyStore(path).Write(ctx, `{"app_id": "app-a", "approved_key": "a secret", "next_key": null}`))

	if keys := must[appKeys](t)(keysAt(path, "app-a").find(ctx)); keys != (appKeys{}) {
		t.Errorf("keys = %+v", keys)
	}
	if log.Len() == 0 || strings.Contains(log.String(), "a secret") {
		t.Errorf("log = %s", &log)
	}

	check(t, FileKeyStore(path).Write(ctx, ""))
	check(t, keysAt(path, "app-other").makeNext(ctx))
	if keys := must[appKeys](t)(keysAt(path, "app-a").find(ctx)); keys != (appKeys{}) {
		t.Errorf("keys of another app = %+v", keys)
	}
}
