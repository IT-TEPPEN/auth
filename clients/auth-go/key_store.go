package teppenauth

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// KeyStore is where the app keeps its private key: one text, a secret. Every process of the app uses the
// same place.
type KeyStore interface {
	// Read returns "" until the first Write.
	Read(ctx context.Context) (text string, err error)
	// Write replaces the text as a whole.
	Write(ctx context.Context, text string) error
}

func FileKeyStore(path string) KeyStore { return fileKeyStore{path} }

type fileKeyStore struct{ path string }

func (s fileKeyStore) Read(context.Context) (string, error) {
	text, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	return string(text), err
}

func (s fileKeyStore) Write(_ context.Context, text string) error {
	directory := filepath.Dir(s.path)
	if _, err := os.Stat(directory); errors.Is(err, fs.ErrNotExist) {
		if err := os.MkdirAll(directory, 0o700); err != nil {
			return err
		}
		// A secret stays out of the repository.
		if err := os.WriteFile(filepath.Join(directory, ".gitignore"), []byte("*\n"), 0o600); err != nil {
			return err
		}
	}
	// Renamed into place, so that a reader never sees half of it.
	temporary, err := os.CreateTemp(directory, filepath.Base(s.path)+".*") // of mode 0600
	if err != nil {
		return err
	}
	_, err = temporary.WriteString(text)
	if err = errors.Join(err, temporary.Close()); err == nil {
		err = os.Rename(temporary.Name(), s.path)
	}
	if err != nil {
		return errors.Join(err, os.Remove(temporary.Name()))
	}
	return nil
}
