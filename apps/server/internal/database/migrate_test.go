package database_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/openpost/backend/internal/database"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/testdb"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
)

// Tables of a fresh database without schema_versions. Raise it with a schema
// file that adds tables.
const schemaTables = 264

func appliedSchemaVersions(t *testing.T, db *bun.DB) []int64 {
	t.Helper()
	var versions []int64
	require.NoError(t, db.NewRaw("SELECT version FROM schema_versions ORDER BY version").Scan(t.Context(), &versions))
	return versions
}

func latestVersions(t *testing.T) []int64 {
	t.Helper()
	versions, err := database.ShippedSchemaVersions()
	require.NoError(t, err)
	return versions
}

func nextVersion(t *testing.T) int64 {
	t.Helper()
	versions := latestVersions(t)
	return versions[len(versions)-1] + 1
}

func tableExists(t *testing.T, db *bun.DB, table string) bool {
	t.Helper()
	var exists bool
	require.NoError(t, db.NewRaw("SELECT to_regclass(?) IS NOT NULL", table).Scan(t.Context(), &exists))
	return exists
}

func extensionInstalled(t *testing.T, db *bun.DB, name string) bool {
	t.Helper()
	var count int
	require.NoError(t, db.NewRaw("SELECT count(*) FROM pg_extension WHERE extname = ?", name).Scan(t.Context(), &count))
	return count == 1
}

func TestMigrateCreatesTheSchemaOnAnEmptyDatabase(t *testing.T) {
	t.Parallel()
	db := testdb.Open(t, testdb.NewEmptyURL(t))

	err := database.RequireCurrentSchema(t.Context(), db)
	require.ErrorContains(t, err, "openpost migrate")

	require.NoError(t, database.Migrate(t.Context(), db))
	require.NoError(t, database.RequireCurrentSchema(t.Context(), db))
	require.Equal(t, latestVersions(t), appliedSchemaVersions(t, db))

	var tables int
	require.NoError(t, db.NewRaw("SELECT count(*) FROM information_schema.tables WHERE table_schema = 'public' AND table_name <> 'schema_versions'").Scan(t.Context(), &tables))
	require.Equal(t, schemaTables, tables)
	for _, extension := range []string{"citext", "pg_trgm", "unaccent"} {
		require.True(t, extensionInstalled(t, db, extension), extension)
	}

	// The jobs trigger from the baseline is live.
	_, err = db.ExecContext(t.Context(), `INSERT INTO jobs (id, type, payload, status, run_at)
		VALUES ('job-1', 'publish_publication', '{}', 'pending', now())`)
	require.ErrorContains(t, err, "active publication jobs require scope_id")

	require.NoError(t, database.Migrate(t.Context(), db), "a second run is a no-op")
	require.Equal(t, latestVersions(t), appliedSchemaVersions(t, db))
}

// The server stays down while a schema file fails, and an empty database hides
// what rows refuse: a trigger against updates, a new column without a default.
func TestMigrateRunsOnADatabaseInUse(t *testing.T) {
	t.Parallel()
	db := testdb.Open(t, testdb.NewEmptyURL(t))
	require.NoError(t, database.MigrateUpTo(t.Context(), db, 9036))
	rows, err := os.ReadFile("testdata/database_in_use_at_9036.sql")
	require.NoError(t, err)
	require.NoError(t, db.RunInTx(t.Context(), nil, func(ctx context.Context, tx bun.Tx) error {
		_, err := tx.ExecContext(ctx, string(rows))
		return err
	}))

	require.NoError(t, database.Migrate(t.Context(), db))

	// 9037 tells older receipts whether their sender could approve.
	var approving []string
	require.NoError(t, db.NewRaw("SELECT id FROM publication_authorizations WHERE actor_approves").Scan(t.Context(), &approving))
	require.Equal(t, []string{"by-admin"}, approving)
	_, err = db.ExecContext(t.Context(), "UPDATE publication_authorizations SET actor_approves = true")
	require.ErrorContains(t, err, "receipts are immutable")

	// 9057 names a feed's items as the next read looks for them.
	var names []string
	require.NoError(t, db.NewRaw("SELECT guid FROM content_feed_items ORDER BY id").Scan(t.Context(), &names))
	digest := sha256.Sum256([]byte(strings.Repeat("long name ", 120)))
	require.Equal(t, []string{"sha256:" + hex.EncodeToString(digest[:]), "short name"}, names)
}

func TestMigrateRollsBackAFailingFile(t *testing.T) {
	t.Parallel()
	db := testdb.Open(t, testdb.NewEmptyURL(t))
	require.NoError(t, database.Migrate(t.Context(), db))
	next := nextVersion(t)
	broken := map[string]string{
		formatName(next, "broken"): `CREATE TABLE v8_rollback_probe (id integer); SELECT 1 / 0;`,
	}

	err := database.MigrateWithExtraFiles(t.Context(), db, broken)
	require.ErrorContains(t, err, "division by zero")
	require.False(t, tableExists(t, db, "v8_rollback_probe"), "statements before the failure roll back")
	require.Equal(t, latestVersions(t), appliedSchemaVersions(t, db))

	fixed := map[string]string{formatName(next, "broken"): `CREATE TABLE v8_rollback_probe (id integer);`}
	require.NoError(t, database.MigrateWithExtraFiles(t.Context(), db, fixed), "the lock was released")
	require.True(t, tableExists(t, db, "v8_rollback_probe"))
	require.Equal(t, append(latestVersions(t), next), appliedSchemaVersions(t, db))
}

func TestMigrateAllowsGapsBetweenSchemaVersions(t *testing.T) {
	t.Parallel()
	db := testdb.Open(t, testdb.NewEmptyURL(t))
	require.NoError(t, database.Migrate(t.Context(), db))
	later := nextVersion(t) + 10
	evenLater := later + 7

	require.NoError(t, database.MigrateWithExtraFiles(t.Context(), db, map[string]string{
		formatName(evenLater, "second"): `CREATE TABLE v8_gap_second (id integer);`,
		formatName(later, "first"):      `CREATE TABLE v8_gap_first (id integer); ALTER TABLE v8_gap_first ADD COLUMN later integer;`,
	}))
	require.True(t, tableExists(t, db, "v8_gap_first"))
	require.True(t, tableExists(t, db, "v8_gap_second"))
	require.Equal(t, append(latestVersions(t), later, evenLater), appliedSchemaVersions(t, db))
}

func TestMigrateRefusesDuplicateSchemaVersions(t *testing.T) {
	t.Parallel()
	db := testdb.Open(t, testdb.NewEmptyURL(t))
	next := nextVersion(t)

	err := database.MigrateWithExtraFiles(t.Context(), db, map[string]string{
		formatName(next, "one"): `SELECT 1;`,
		formatName(next, "two"): `SELECT 1;`,
	})
	require.ErrorContains(t, err, "share version")
	require.False(t, tableExists(t, db, "schema_versions"), "nothing runs when the file set is invalid")
}

func TestMigrateRefusesADatabaseWithAnUnknownSchemaVersion(t *testing.T) {
	t.Parallel()
	db := testdb.Open(t, testdb.NewEmptyURL(t))
	removed, kept := nextVersion(t), nextVersion(t)+5
	require.NoError(t, database.MigrateWithExtraFiles(t.Context(), db, map[string]string{
		formatName(removed, "other_build"): `SELECT 1;`,
		formatName(kept, "shared"):         `SELECT 1;`,
	}))

	// A binary without the file refuses the database, whether the version is
	// above its latest or inside a gap of its range.
	err := database.Migrate(t.Context(), db)
	require.ErrorContains(t, err, "does not know")
	err = database.MigrateWithExtraFiles(t.Context(), db, map[string]string{formatName(kept, "shared"): `SELECT 1;`})
	require.ErrorContains(t, err, fmt.Sprintf("schema version %d, which this OpenPost binary does not know", removed))
}

// Going back to the version before has to work after a file that only adds.
func TestMigrateStartsOnANewerDatabaseThatKeepsItWorking(t *testing.T) {
	t.Parallel()
	db := testdb.Open(t, testdb.NewEmptyURL(t))
	next := nextVersion(t)
	require.NoError(t, database.MigrateWithExtraFiles(t.Context(), db, map[string]string{
		formatName(next, "adds"): "-- rollback: safe\nCREATE TABLE rollback_probe (id integer);",
	}))
	require.NoError(t, database.Migrate(t.Context(), db), "the version before starts")
	require.NoError(t, database.RequireCurrentSchema(t.Context(), db))
	_, err := db.ExecContext(t.Context(), "ALTER TABLE jobs ADD COLUMN rollback_probe text")
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(), "INSERT INTO jobs (id, type, payload, status, run_at) VALUES ('job-1', 'probe', '{}', 'pending', now())")
	require.NoError(t, err)
	var job models.Job
	require.NoError(t, db.NewSelect().Model(&job).ColumnExpr("job.*").Scan(t.Context()), "it reads rows with a column it does not know")
	require.Equal(t, "job-1", job.ID)

	require.NoError(t, database.MigrateWithExtraFiles(t.Context(), db, map[string]string{
		formatName(next, "adds"):      "-- rollback: safe\nCREATE TABLE rollback_probe (id integer);",
		formatName(next+1, "removes"): "-- rollback: unsafe\nDROP TABLE rollback_probe;",
	}), "and the newer one can come back")
	require.ErrorContains(t, database.Migrate(t.Context(), db), fmt.Sprintf("schema version %d", next+1))
}

func TestSchemaFilesSayWhetherARollbackIsSafe(t *testing.T) {
	t.Parallel()
	for body, want := range map[string]string{
		"CREATE TABLE a (id text);":                                                            "must say whether",
		"-- rollback: safe\nALTER TABLE a DROP COLUMN b;":                                      "DROP COLUMN",
		"-- rollback: safe\nALTER TABLE a RENAME COLUMN b TO c;":                               "RENAME",
		"-- rollback: safe\nALTER TABLE a ALTER COLUMN b SET NOT NULL;":                        "SET NOT NULL",
		"-- rollback: safe\nALTER TABLE a ALTER COLUMN b TYPE bigint;":                         "TYPE",
		"-- rollback: safe\nALTER TABLE a ADD COLUMN b text NOT NULL;":                         "required column",
		"-- rollback: safe\nALTER TABLE a ADD CONSTRAINT c CHECK (b > 0);":                     "ADD CONSTRAINT",
		"-- rollback: safe\nCREATE UNIQUE INDEX i ON a (b);":                                   "unique",
		"-- rollback: unsafe\nDROP TABLE a;":                                                   "",
		"-- rollback: safe\nCREATE TABLE a (b text NOT NULL); CREATE UNIQUE INDEX i ON a (b);": "",
		"-- Nothing is dropped: no DROP TABLE.\n-- rollback: safe\nALTER TABLE a ADD COLUMN b boolean NOT NULL DEFAULT false, ADD COLUMN c text;": "",
	} {
		safe, err := database.RollbackSafe(nextVersion(t)+9053, body)
		if want != "" {
			require.ErrorContains(t, err, want, body)
			continue
		}
		require.NoError(t, err, body)
		require.Equal(t, !strings.Contains(body, "unsafe"), safe, body)
	}
}

func TestConcurrentMigrationsSerializeOnTheAdvisoryLock(t *testing.T) {
	t.Parallel()
	url := testdb.NewEmptyURL(t)
	first, second := testdb.Open(t, url), testdb.Open(t, url)

	// A runner waits while another session holds the lock.
	holder, err := first.Conn(t.Context())
	require.NoError(t, err)
	_, err = holder.ExecContext(t.Context(), "SELECT pg_advisory_lock(?)", int64(0x4f70656e506f7374))
	require.NoError(t, err)
	blocked := make(chan error, 1)
	go func() { blocked <- database.Migrate(context.WithoutCancel(t.Context()), second) }()
	select {
	case err := <-blocked:
		t.Fatalf("migration ran while the lock was held: %v", err)
	case <-time.After(300 * time.Millisecond):
	}
	require.False(t, tableExists(t, first, "schema_versions"))
	_, err = holder.ExecContext(t.Context(), "SELECT pg_advisory_unlock(?)", int64(0x4f70656e506f7374))
	require.NoError(t, err)
	require.NoError(t, holder.Close())
	select {
	case err := <-blocked:
		require.NoError(t, err)
	case <-time.After(time.Minute):
		t.Fatal("migration did not resume after the lock was released")
	}

	// Two runners racing on a fresh database apply each file once.
	raced := testdb.NewEmptyURL(t)
	runners := []*bun.DB{testdb.Open(t, raced), testdb.Open(t, raced)}
	var wait sync.WaitGroup
	errs := make([]error, len(runners))
	for i, db := range runners {
		wait.Go(func() { errs[i] = database.Migrate(t.Context(), db) })
	}
	wait.Wait()
	for _, err := range errs {
		require.NoError(t, err)
	}
	require.Equal(t, latestVersions(t), appliedSchemaVersions(t, runners[0]))
}

func formatName(version int64, name string) string {
	return fmt.Sprintf("%04d_%s.sql", version, name)
}
