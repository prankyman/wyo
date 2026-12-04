// Package storekit opens the wyo server's real database for a test: a new SQLite file in the test's own folder with the
// real migrations applied, closed when the test ends. A test never uses a stand-in for the database.
//
// A new database is a copy of one migrated once per test process (store.CreateFrom), not migrated again for every test:
// migrating took 2.5 s per database under the race detector on 2026-12-04 (fifteen migrations), and the tests of the wyo server's
// API made 567 of them in one test. The copy is opened as any database is: every migration's checksum is compared.
package storekit

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/prankyman/wyo/internal/store"
)

// migrated is the copy every new database of this test process is made from, made at the first need.
var migrated = sync.OnceValues(func() ([]byte, error) { return makeImage("") })

// makeImage migrates a database in a folder of its own under parent (the system's temporary folder when parent is empty),
// copies it whole, reads the copy and removes the folder before it returns, so no file outlives the making.
func makeImage(parent string) (image []byte, err error) {
	dir, err := os.MkdirTemp(parent, "wyo-storekit-")
	if err != nil {
		return nil, err
	}

	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()

	s, err := store.Open(context.Background(), filepath.Join(dir, "migrated.db"))
	if err != nil {
		return nil, err
	}

	copyPath := filepath.Join(dir, "copy.db")
	if err := errors.Join(s.CopyTo(context.Background(), copyPath), s.Close()); err != nil {
		return nil, err
	}

	return os.ReadFile(filepath.Clean(copyPath))
}

// Open returns a store on a new database file.
func Open(t testing.TB) *store.Store {
	t.Helper()

	return OpenAt(t, filepath.Join(t.TempDir(), "wyo.db"))
}

// OpenAt returns a store on the database file at path: a file that exists is opened as it is, and where none is, a new one
// is made from the migrated copy. It is closed when the test ends.
func OpenAt(t testing.TB, path string) *store.Store {
	t.Helper()

	s, err := openAt(t.Context(), path)
	if err != nil {
		t.Fatalf("open the database %s: %v", path, err)
	}

	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Errorf("close the database: %v", err)
		}
	})

	return s
}

func openAt(ctx context.Context, path string) (*store.Store, error) {
	if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
		return store.Open(ctx, path)
	}

	image, err := migrated()
	if err != nil {
		return nil, err
	}

	return store.CreateFrom(ctx, path, image)
}
