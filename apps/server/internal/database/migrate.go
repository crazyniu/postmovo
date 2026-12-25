package database

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/uptrace/bun"
)

//go:embed schema/*.sql
var embeddedSchema embed.FS

const (
	// migrationLockID is the session advisory lock every migrating process
	// takes, so concurrent starts apply each file once.
	migrationLockID int64 = 0x4f70656e506f7374
)

var schemaFileName = regexp.MustCompile(`^(\d{4})_[a-z0-9_]+\.sql$`)

// firstMarkedVersion is the first schema file that has to say whether the
// version before it keeps working on the changed database.
const firstMarkedVersion = 9053

var (
	rollbackMark = regexp.MustCompile(`(?m)^-- rollback: (safe|unsafe)\b`)
	sqlComment   = regexp.MustCompile(`--[^\n]*`)
	createdTable = regexp.MustCompile(`(?i)\bCREATE TABLE (?:IF NOT EXISTS )?([a-z0-9_]+)`)
	uniqueIndex  = regexp.MustCompile(`(?i)\bCREATE UNIQUE INDEX (?:IF NOT EXISTS )?\S+ ON ([a-z0-9_]+)`)
	addedColumn  = regexp.MustCompile(`(?i)\bADD COLUMN [^,;]*`)
	// What an older server still reads, or writes in a way that is refused now.
	breakingChange = regexp.MustCompile(`(?i)\b(DROP (?:TABLE|COLUMN|VIEW|TYPE)|RENAME|SET NOT NULL|ALTER COLUMN \S+ (?:SET DATA )?TYPE|ADD (?:CONSTRAINT|CHECK|UNIQUE|PRIMARY KEY|FOREIGN KEY)|CREATE (?:CONSTRAINT )?TRIGGER)\b`)
)

// schemaFile is one ordered migration. Each runs in its own transaction.
type schemaFile struct {
	Version int64
	Name    string
	SQL     string
	// RollbackSafe means the servers before this file keep working after it ran.
	RollbackSafe bool
}

// rollbackSafe reads the mark of a schema file. A file that calls itself safe
// must not contain a change that an older server trips over.
func rollbackSafe(version int64, name, body string) (bool, error) {
	mark := rollbackMark.FindStringSubmatch(body)
	if mark == nil {
		if version >= firstMarkedVersion {
			return false, fmt.Errorf("schema file %q must say whether the version before it keeps working: add the line \"-- rollback: safe\" or \"-- rollback: unsafe\"", name)
		}
		return false, nil
	}
	if mark[1] != "safe" {
		return false, nil
	}
	statements := sqlComment.ReplaceAllString(body, "")
	if found := breakingChange.FindString(statements); found != "" {
		return false, fmt.Errorf("schema file %q is marked as safe for a rollback but contains %q", name, found)
	}
	for _, column := range addedColumn.FindAllString(statements, -1) {
		upper := strings.ToUpper(column)
		if strings.Contains(upper, "NOT NULL") && !strings.Contains(upper, "DEFAULT") {
			return false, fmt.Errorf("schema file %q is marked as safe for a rollback but adds a required column without a default", name)
		}
	}
	created := map[string]bool{}
	for _, table := range createdTable.FindAllStringSubmatch(statements, -1) {
		created[strings.ToLower(table[1])] = true
	}
	for _, index := range uniqueIndex.FindAllStringSubmatch(statements, -1) {
		if !created[strings.ToLower(index[1])] {
			return false, fmt.Errorf("schema file %q is marked as safe for a rollback but makes values of the older table %q unique", name, index[1])
		}
	}
	return true, nil
}

// Migrate brings the database to the schema shipped in this binary.
func Migrate(ctx context.Context, db *bun.DB) error {
	files, err := loadSchemaFiles(schemaFS())
	if err != nil {
		return err
	}
	return migrate(ctx, db, files)
}

// RequireCurrentSchema keeps long-lived web and worker roles from serving
// against a schema that the migrate role has not finished.
func RequireCurrentSchema(ctx context.Context, db *bun.DB) error {
	files, err := loadSchemaFiles(schemaFS())
	if err != nil {
		return err
	}
	if err := requireApplied(ctx, db, files); err != nil {
		return fmt.Errorf("database schema is not current; run openpost migrate first: %w", err)
	}
	return nil
}

var (
	schemaHashOnce  sync.Once
	schemaHashValue string
	schemaHashErr   error
)

// SchemaHash returns a deterministic SHA-256 hex digest of all embedded SQL
// schema migrations, allowing test runners to reuse one migrated template
// database across packages and runs when the schema has not changed.
func SchemaHash() (string, error) {
	schemaHashOnce.Do(func() {
		files, err := loadSchemaFiles(schemaFS())
		if err != nil {
			schemaHashErr = err
			return
		}
		h := sha256.New()
		for _, f := range files {
			fmt.Fprintf(h, "%04d:%s\x00", f.Version, f.Name)
			h.Write([]byte(f.SQL))
			h.Write([]byte{0})
		}
		schemaHashValue = hex.EncodeToString(h.Sum(nil))
	})
	return schemaHashValue, schemaHashErr
}

func schemaFS() fs.FS {
	sub, err := fs.Sub(embeddedSchema, "schema")
	if err != nil {
		panic(err) // The embed pattern guarantees the directory.
	}
	return sub
}

// loadSchemaFiles reads NNNN_name.sql files in version order. Versions must be
// unique and start at the baseline; gaps are allowed so parallel work can
// reserve number ranges.
func loadSchemaFiles(fsys fs.FS) ([]schemaFile, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, fmt.Errorf("read schema files: %w", err)
	}
	files := make([]schemaFile, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		match := schemaFileName.FindStringSubmatch(entry.Name())
		if match == nil {
			return nil, fmt.Errorf("schema file %q must be named NNNN_name.sql", entry.Name())
		}
		version, err := strconv.ParseInt(match[1], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("schema file %q: %w", entry.Name(), err)
		}
		body, err := fs.ReadFile(fsys, entry.Name())
		if err != nil {
			return nil, fmt.Errorf("read schema file %q: %w", entry.Name(), err)
		}
		safe, err := rollbackSafe(version, entry.Name(), string(body))
		if err != nil {
			return nil, err
		}
		files = append(files, schemaFile{Version: version, Name: entry.Name(), SQL: string(body), RollbackSafe: safe})
	}
	if len(files) == 0 {
		return nil, errors.New("no schema files")
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Version < files[j].Version })
	if files[0].Version != 1 {
		return nil, fmt.Errorf("schema file %q comes before the baseline: want version 0001 first", files[0].Name)
	}
	for i := 1; i < len(files); i++ {
		if files[i].Version == files[i-1].Version {
			return nil, fmt.Errorf("schema files %q and %q share version %04d", files[i-1].Name, files[i].Name, files[i].Version)
		}
	}
	return files, nil
}

func migrate(ctx context.Context, db *bun.DB, files []schemaFile) (err error) {
	conn, err := db.DB.Conn(ctx)
	if err != nil {
		return fmt.Errorf("open migration connection: %w", err)
	}
	defer func() { _ = conn.Close() }()

	if _, err := conn.ExecContext(ctx, "SELECT pg_advisory_lock($1)", migrationLockID); err != nil {
		return fmt.Errorf("acquire migration lock: %w", err)
	}
	defer func() {
		releaseCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if _, unlockErr := conn.ExecContext(releaseCtx, "SELECT pg_advisory_unlock($1)", migrationLockID); unlockErr != nil && err == nil {
			err = fmt.Errorf("release migration lock: %w", unlockErr)
		}
	}()

	if _, err := conn.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_versions (
		version BIGINT PRIMARY KEY,
		name TEXT NOT NULL,
		applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
	)`); err != nil {
		return fmt.Errorf("create schema_versions: %w", err)
	}
	if _, err := conn.ExecContext(ctx, "ALTER TABLE schema_versions ADD COLUMN IF NOT EXISTS rollback_safe BOOLEAN NOT NULL DEFAULT false"); err != nil {
		return fmt.Errorf("extend schema_versions: %w", err)
	}
	applied, err := appliedVersions(ctx, conn)
	if err != nil {
		return err
	}
	known := make(map[int64]bool, len(files))
	for _, file := range files {
		known[file.Version] = true
	}
	for version, safe := range applied {
		if known[version] {
			continue
		}
		if !safe {
			return fmt.Errorf("database has schema version %d, which this OpenPost binary does not know; it was migrated by a newer or different build", version)
		}
		log.Printf("The database has schema version %d of a newer build, which keeps this one working", version)
	}

	for _, file := range files {
		if _, done := applied[file.Version]; done {
			continue
		}
		started := time.Now()
		if err := applySchemaFile(ctx, conn, file); err != nil {
			return err
		}
		log.Printf("Applied schema %s in %s", file.Name, time.Since(started).Round(time.Millisecond))
	}
	return nil
}

// appliedVersions maps every version in the database to whether the servers
// before it keep working.
func appliedVersions(ctx context.Context, conn *sql.Conn) (map[int64]bool, error) {
	rows, err := conn.QueryContext(ctx, "SELECT version, rollback_safe FROM schema_versions")
	if err != nil {
		return nil, fmt.Errorf("read schema_versions: %w", err)
	}
	defer func() { _ = rows.Close() }()
	applied := map[int64]bool{}
	for rows.Next() {
		var version int64
		var safe bool
		if err := rows.Scan(&version, &safe); err != nil {
			return nil, fmt.Errorf("read schema_versions: %w", err)
		}
		applied[version] = safe
	}
	return applied, rows.Err()
}

func applySchemaFile(ctx context.Context, conn *sql.Conn, file schemaFile) (err error) {
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin schema %s: %w", file.Name, err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()
	// No arguments: pgx sends the file over the simple protocol, which accepts
	// several statements, and nothing rewrites placeholders in it.
	if _, err := tx.ExecContext(ctx, file.SQL); err != nil {
		return fmt.Errorf("apply schema %s: %w", file.Name, err)
	}
	if _, err := tx.ExecContext(ctx,
		"INSERT INTO schema_versions (version, name, rollback_safe) VALUES ($1, $2, $3)",
		file.Version, file.Name, file.RollbackSafe,
	); err != nil {
		return fmt.Errorf("record schema %s: %w", file.Name, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit schema %s: %w", file.Name, err)
	}
	return nil
}

func requireApplied(ctx context.Context, db bun.IDB, files []schemaFile) error {
	var exists bool
	if err := db.NewRaw("SELECT to_regclass('schema_versions') IS NOT NULL").Scan(ctx, &exists); err != nil {
		return fmt.Errorf("detect schema_versions: %w", err)
	}
	if !exists {
		return errors.New("schema_versions table is missing")
	}
	var versions []int64
	if err := db.NewRaw("SELECT version FROM schema_versions").Scan(ctx, &versions); err != nil {
		return fmt.Errorf("read schema_versions: %w", err)
	}
	applied := make(map[int64]bool, len(versions))
	for _, version := range versions {
		applied[version] = true
	}
	for _, file := range files {
		if !applied[file.Version] {
			return fmt.Errorf("schema %s has not been applied", file.Name)
		}
	}
	return nil
}
