// Copyright (C) 2026 Jacob Hampton, Jamie Murphy, Tom Sharp, Lukas Werner
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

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
