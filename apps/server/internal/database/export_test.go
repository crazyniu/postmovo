package database

import (
	"context"
	"io/fs"
	"slices"
	"testing/fstest"

	"github.com/uptrace/bun"
)

// MigrateWithExtraFiles runs the shipped schema files plus extra ones, keyed by
// file name, through the production runner.
func MigrateWithExtraFiles(ctx context.Context, db *bun.DB, extra map[string]string) error {
	source := fstest.MapFS{}
	shipped, err := fs.ReadDir(schemaFS(), ".")
	if err != nil {
		return err
	}
	for _, entry := range shipped {
		body, err := fs.ReadFile(schemaFS(), entry.Name())
		if err != nil {
			return err
		}
		source[entry.Name()] = &fstest.MapFile{Data: body}
	}
	for name, body := range extra {
		if !rollbackMark.MatchString(body) {
			body = "-- rollback: unsafe\n" + body
		}
		source[name] = &fstest.MapFile{Data: []byte(body)}
	}
	files, err := loadSchemaFiles(source)
	if err != nil {
		return err
	}
	return migrate(ctx, db, files)
}

// MigrateUpTo applies the shipped schema files up to and including version.
func MigrateUpTo(ctx context.Context, db *bun.DB, version int64) error {
	files, err := loadSchemaFiles(schemaFS())
	if err != nil {
		return err
	}
	return migrate(ctx, db, slices.DeleteFunc(files, func(file schemaFile) bool { return file.Version > version }))
}

// RollbackSafe reads a schema file the way the loader does.
func RollbackSafe(version int64, body string) (bool, error) {
	return rollbackSafe(version, "file.sql", body)
}

// ShippedSchemaVersions lists the versions of the embedded schema files in order.
func ShippedSchemaVersions() ([]int64, error) {
	files, err := loadSchemaFiles(schemaFS())
	if err != nil {
		return nil, err
	}
	versions := make([]int64, 0, len(files))
	for _, file := range files {
		versions = append(versions, file.Version)
	}
	return versions, nil
}
