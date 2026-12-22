package db

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// How many database backup files we keep. Older ones are deleted
const keepBackups = 5

// Backup writes a consistent copy of the live database to the directory in the format of:
// <dataDir>/backups/holdshelf-<UTC timestamp>.db
// It also prunes all the old database backups
func (db *DB) backup(ctx context.Context, dataDir string) (string, error) {
	dir := filepath.Join(dataDir, "backups")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create backup dir: %w", err)
	}

	name := "holdshelf-" + time.Now().UTC().Format("20060102T150405Z") + ".db"
	dest := filepath.Join(dir, name)

	// VACUUM INTO is a SQLite built-in which does a "copy this database to a new file"
	if _, err := db.Write.ExecContext(ctx, "VACUUM INTO ?", dest); err != nil {
		return "", fmt.Errorf("backup database %w", err)
	}
	if err := pruneBackups(dir, keepBackups); err != nil {
		return "", err
	}
	return dest, nil
}

func pruneBackups(dir string, keep int) error {
	files, err := filepath.Glob(filepath.Join(dir, "holdshelf-*.db"))
	if err != nil {
		return err
	}
	if len(files) <= keep {
		return nil
	}

	slices.Sort(files) // oldest first
	for _, f := range files[:len(files)-keep] {
		if err := os.Remove(f); err != nil {
			return fmt.Errorf("prune backup: %w", err)
		}
	}
	return nil
}
