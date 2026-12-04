package store_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/prankyman/wyo/internal/store"
)

// copyOf is the bytes of a whole copy of the database s, as CopyTo writes it.
func copyOf(t *testing.T, s *store.Store) []byte {
	t.Helper()

	path := filepath.Join(t.TempDir(), "copy.db")
	if err := s.CopyTo(t.Context(), path); err != nil {
		t.Fatalf("CopyTo: %v", err)
	}

	content, err := os.ReadFile(path) //nolint:gosec // G304: a file of the test's own temporary folder
	if err != nil {
		t.Fatalf("read the copy: %v", err)
	}

	return content
}

func TestADatabaseMadeFromACopyIsNewAndCarriesEveryMigration(t *testing.T) {
	t.Parallel()

	original, err := store.Open(t.Context(), filepath.Join(t.TempDir(), "wyo.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	t.Cleanup(func() { _ = original.Close() })

	path := filepath.Join(t.TempDir(), "made.db")

	made, err := store.CreateFrom(t.Context(), path, copyOf(t, original))
	if err != nil {
		t.Fatalf("CreateFrom: %v", err)
	}

	t.Cleanup(func() { _ = made.Close() })

	if !made.Created() {
		t.Fatal("a database made where no file was is new, as one Open makes")
	}

	if err := made.Ready(t.Context()); err != nil {
		t.Fatalf("the database made from a copy is not ready: %v", err)
	}

	want, err := original.AppliedMigrations(t.Context())
	if err != nil {
		t.Fatalf("AppliedMigrations of the original: %v", err)
	}

	got, err := made.AppliedMigrations(t.Context())
	if err != nil {
		t.Fatalf("AppliedMigrations of the made one: %v", err)
	}

	same := func(a, b store.AppliedMigration) bool {
		return a.Version == b.Version && a.Name == b.Name && a.Checksum == b.Checksum && a.AppliedAt.Equal(b.AppliedAt)
	}

	if !slices.EqualFunc(got, want, same) {
		t.Fatalf("migrations %v, want the original's %v", got, want)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}

	if mode := info.Mode().Perm(); mode != 0o600 {
		t.Fatalf("mode %o, want 600: only the owner may read the database", mode)
	}
}

func TestADatabaseIsNeverMadeFromACopyOverAFileThatExists(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "wyo.db")
	if err := os.WriteFile(path, []byte("kept"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	_, err := store.CreateFrom(t.Context(), path, []byte("a copy"))
	if !errors.Is(err, fs.ErrExist) {
		t.Fatalf("got %v, want the refusal of a file that exists", err)
	}

	if content, _ := os.ReadFile(path); string(content) != "kept" { //nolint:gosec // G304: the test's own file
		t.Fatalf("the file holds %q, want what it held", content)
	}
}

func TestACopyWhoseMigrationsAreNotThisProgramsIsRefused(t *testing.T) {
	t.Parallel()

	other, err := store.OpenWith(t.Context(), filepath.Join(t.TempDir(), "other.db"), migrations("CREATE TABLE a (x INTEGER);"))
	if err != nil {
		t.Fatalf("OpenWith: %v", err)
	}

	t.Cleanup(func() { _ = other.Close() })

	_, err = store.CreateFrom(t.Context(), filepath.Join(t.TempDir(), "made.db"), copyOf(t, other))

	var changed *store.ChangedMigrationError
	if !errors.As(err, &changed) || changed.Version != 1 {
		t.Fatalf("got %v, want the refusal of migration 1, which this program applies otherwise", err)
	}
}
