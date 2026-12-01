package database

import (
	"os"
	"path/filepath"
	"testing"
)

// During tests ConstructDatabasePath has to return a new file directly in the temp folder,
// both when SUPERTEXT_DATA_DIR is set (as it is for the service on the Raspberry Pi) and
// when it isn't (the real database is then in the user's config folder)
func TestConstructDatabasePath(t *testing.T) {
	for _, dataDir := range []string{"", filepath.Join(t.TempDir(), "real-data")} {
		t.Setenv("SUPERTEXT_DATA_DIR", dataDir)

		path := ConstructDatabasePath()
		if filepath.Dir(path) != filepath.Clean(os.TempDir()) {
			t.Errorf("with SUPERTEXT_DATA_DIR=%q: got %s, want a file directly in %s", dataDir, path, os.TempDir())
		}
	}
}
