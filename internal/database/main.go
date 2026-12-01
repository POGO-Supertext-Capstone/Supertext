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
	"fmt"
	"log"
	"os"
	"path/filepath"
	"testing"
	"uuid"

	bolt "go.etcd.io/bbolt"
)

type DataStore struct {
	db   *bolt.DB
	path string
}

// Update this number whenever the database schema changes
// Ver 1: initial version
// Ver 2: slide id field in json switch from integer to string
const DATABASE_SCHEMA_VERSION = "2"

// Gets the filesystem path where to store the database
// The database is either stored within XDG_CONFIG_HOME or XDG_DATA_HOME ($HOME/.config, $HOME/.local/share) respectively,
// within the Supertext folder.
//
// When in testing, the database path is randomly generated to a file within the operating system temp directory ($TMPDIR or /tmp).
//
// If SUPERTEXT_DATA_DIR is set (outside of testing), the database is stored directly in that folder instead
// The Raspberry Pi service sets it to /etc/supertext
func ConstructDatabasePath() string {
	if testing.Testing() {
		return filepath.Join(os.TempDir(), uuid.New().String()+".db")
	}

	if dataDir := os.Getenv("SUPERTEXT_DATA_DIR"); dataDir != "" {
		if err := os.MkdirAll(dataDir, 0750); err != nil {
			log.Fatalf("Unable to create storage directory %s: %s", dataDir, err)
		}
		return filepath.Join(dataDir, "database.db")
	}

	dir, dirErr := os.UserConfigDir()
	if dirErr != nil {
		dir = os.Getenv("XDG_DATA_HOME")
		if dir == "" {
			log.Fatal("Missing both XDG_CONFIG_HOME and XDG_DATA_HOME, config")
		}
	}

	dirErr = os.Mkdir(filepath.Join(dir, "Supertext"), 0750)
	if dirErr != nil && !os.IsExist(dirErr) {
		log.Fatal("Unable to create storage directory")
	}

	configPath := filepath.Join(dir, "Supertext", "database.db")
	return configPath
}

// Opens the Database file in read-write mode, returning the DataStore struct.
// Ensures the default buckets are provided and the database schema version matches. If it doesn't match,
// it is possible to perform migrations as necessary.
//
// Remember to run Close() before the application exits, to ensure transactions are safely written and the database
// isn't corrupted.
func Open() (*DataStore, error) {
	path := ConstructDatabasePath()

	db, err := bolt.Open(path, 0600, nil)
	if err != nil {
		return nil, err
	}

	db.Update(func(tx *bolt.Tx) error {
		b, err := tx.CreateBucketIfNotExists([]byte("supertext"))
		if err != nil {
			return fmt.Errorf("Creating default bucket failed: %s", err)
		}

		sv := b.Get([]byte("schema"))
		if sv == nil {
			err = b.Put([]byte("schema"), []byte(DATABASE_SCHEMA_VERSION))
			return err
		}

		if string(sv) != DATABASE_SCHEMA_VERSION {
			log.Print("Database schema out of date")
		}

		return nil
	})

	return &DataStore{
		db,
		path,
	}, nil
}

// Closes the database, releasing the file-lock. Use Open() to re-open the database instance
//
// Do not run a transaction on the closed database.
func (ds *DataStore) Close() {
	ds.db.Close()
}

// Gets the current database schema version.
//
// This function is thread-safe
func (ds *DataStore) GetVersion() (string, error) {
	var schema string

	err := ds.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte("supertext"))
		v := b.Get([]byte("schema"))
		schema = string(v)
		return nil
	})

	return schema, err
}
