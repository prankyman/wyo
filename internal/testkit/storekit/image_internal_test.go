package storekit

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMakingTheMigratedDatabaseLeavesNoFileBehind(t *testing.T) {
	t.Parallel()

	parent := t.TempDir()

	migrated, err := makeImage(parent)
	if err != nil {
		t.Fatalf("makeImage: %v", err)
	}

	if len(migrated) == 0 {
		t.Fatal("the migrated database is empty")
	}

	left, err := os.ReadDir(parent)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}

	if len(left) != 0 {
		t.Fatalf("%d entries left in %s after making the migrated database, want none: %v", len(left), parent, left)
	}
}

func TestMakingTheMigratedDatabaseFailsWhereNoFolderCanBeMade(t *testing.T) {
	t.Parallel()

	missing := filepath.Join(t.TempDir(), "no", "such", "folder")

	if _, err := makeImage(missing); err == nil {
		t.Fatal("makeImage in a folder that does not exist must fail")
	}
}
