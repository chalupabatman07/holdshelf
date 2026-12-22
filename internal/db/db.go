package db

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"runtime"

	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite" // pure-Go SQLite driver, registers itself as "sqlite"

	"github.com/chalupabatman07/holdshelf/internal/db/gen"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

const Filename = "holdshelf.db"

type DB struct {
	Write *sql.DB
	Read  *sql.DB

	// Writer and Reader are the sqlc queries bound to each pool
	Writer *gen.Queries
	Reader *gen.Queries
}

func Open(ctx context.Context, logger *slog.Logger, dataDir string) (*DB, error) {
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}

	path := filepath.Join(dataDir, Filename)
	_, statErr := os.Stat(path)
	existed := statErr == nil

	// Pragmas that are applied by the driver to every new connection
	//   journal_mode=WAL    readers don't block the writer and vice versa
	//   busy_timeout=5000   wait up to 5s for a lock instead of failing immediately
	//   foreign_keys=ON     SQLite ships with FK enforcement off so we need to turn it on
	//   synchronous=NORMAL  safe with WAL and much faster than FULL
	pragmas := url.Values{"_pragma": {
		"journal_mode(WAL)",
		"busy_timeout(5000)",
		"foreign_keys(ON)",
		"synchronous(NORMAL)",
	}}

	// _txlock=immediate makes BEGIN take the write lock up front
	// This avoids deadlock style SQLITE_BUSY errors when a read transaction later tries to write
	writeDSN := dsn(path, pragmas, "_txlock", "immediate")
	write, err := sql.Open("sqlite", writeDSN)
	if err != nil {
		return nil, fmt.Errorf("open writer: %w", err)
	}
	write.SetMaxOpenConns(1)

	readPragmas := url.Values{"_pragma": append(pragmas["_pragma"], "query_only(1)")}
	read, err := sql.Open("sqlite", dsn(path, readPragmas))
	if err != nil {
		write.Close()
		return nil, fmt.Errorf("open reader: %w", err)
	}
	read.SetMaxOpenConns(max(4, runtime.NumCPU()))

	// TODO: initialize the writer and the reader
	db := &DB{Write: write, Read: read, Writer: gen.New(write), Reader: gen.New(read)}

	if err := write.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping writer: %w", err)
	}

	if err := db.migrate(ctx, logger, dataDir, existed); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func (db *DB) Ping(ctx context.Context) error {
	var one int
	return db.Read.QueryRowContext(ctx, "SELECT 1").Scan(&one)
}

func (db *DB) Close() error {
	rerr := db.Read.Close()
	werr := db.Write.Close()
	if werr != nil {
		return werr
	}
	return rerr
}

func (db *DB) migrate(ctx context.Context, logger *slog.Logger, dataDir string, existed bool) error {
	sub, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		return fmt.Errorf("migrations fs: %w", err)
	}

	provider, err := goose.NewProvider(goose.DialectSQLite3, db.Write, sub)
	if err != nil {
		return fmt.Errorf("goose provider: %w", err)
	}

	pending, err := provider.HasPending(ctx)
	if err != nil {
		return fmt.Errorf("checking pending migrations: %w", err)
	}
	if !pending {
		return nil
	}

	if existed {
		backup, err := db.backup(ctx, dataDir)
		if err != nil {
			return err
		}
		logger.Info("backed up database before migrating", "path", backup)
	}

	results, err := provider.Up(ctx)
	if err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}
	for _, r := range results {
		logger.Info("applied migration", "file", r.Source.Path, "duration", r.Duration)
	}
	return nil
}

func dsn(path string, params url.Values, kv ...string) string {
	q := url.Values{}
	for k, v := range params {
		q[k] = append([]string(nil), v...)
	}
	for i := 0; i+1 < len(kv); i += 2 {
		q.Set(kv[i], kv[i+1])
	}
	return "file:" + filepath.ToSlash(path) + "?" + q.Encode()
}
