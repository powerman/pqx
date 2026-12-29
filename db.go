package pqx

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/lib/pq"
	"github.com/powerman/reflectx"
)

const defaultConnectTimeout = 3 * time.Second

// EnsureTempDB will drop/create new temporary db (e.g. for a test)
// and return dbCfg with DBName of this db together with cleanup func which will drop it.
// It will use dbCfg to connect to existing database first.
//
// DBName of temporary db consists of dbCfg.DBName,
// import path of the caller's package and suffix.
// If it is too long for PostgreSQL then it will be shortened,
// but different names will still be different.
// Recommended value for suffix is your function/test name.
//
// It'll also create schema with name set to dbCfg.User in temporary db.
//
// Time to connect is limited by dbCfg.ConnectTimeout and deadline of ctx,
// or by 3 seconds if neither of them is set.
//
// Cleanup func drops temporary db even if it is still in use.
// It ignores cancellation of ctx.
func EnsureTempDB(ctx context.Context, suffix string, dbCfg Config) (_ Config, cleanup func() error, err error) { //nolint:gocyclo,funlen,cyclop // Not sure is it make sense to split.
	onErr := func(f func() error) {
		if err != nil {
			err = errors.Join(err, f())
		}
	}

	dbCfg, err = dbCfg.Resolve()
	if err != nil {
		return Config{}, nil, err
	}
	db, err := openDB(ctx, dbCfg)
	if err != nil {
		return Config{}, nil, err
	}
	defer onErr(db.Close)

	if dbCfg.DBName == "" {
		dbCfg.DBName = os.Getenv("PGDATABASE")
	}
	dbCfg.DBName = tempDBName(dbCfg.DBName, reflectx.CallerPkgPath(1)+"."+suffix)
	sqlDropDB := fmt.Sprintf("DROP DATABASE %s WITH (FORCE)", pq.QuoteIdentifier(dbCfg.DBName))
	sqlCreateDB := fmt.Sprintf("CREATE DATABASE %s", pq.QuoteIdentifier(dbCfg.DBName))
	_, err = db.ExecContext(ctx, sqlDropDB) //nolint:gosec // pq.QuoteIdentifier ensures safe identifier quoting.
	if err != nil {
		e := new(pq.Error)
		if !errors.As(err, &e) || e.Code.Name() != "invalid_catalog_name" {
			return Config{}, nil, fmt.Errorf("failed to drop temporary db: %w", err)
		}
	}
	_, err = db.ExecContext(ctx, sqlCreateDB) //nolint:gosec // pq.QuoteIdentifier ensures safe identifier quoting.
	if err != nil {
		return Config{}, nil, fmt.Errorf("failed to create temporary db: %w", err)
	}
	dropTempDB := func() error {
		_, err := db.ExecContext(context.WithoutCancel(ctx), sqlDropDB) //nolint:gosec // pq.QuoteIdentifier ensures safe identifier quoting.
		if err != nil {
			return fmt.Errorf("failed to drop temporary db: %w", err)
		}
		return nil
	}
	defer onErr(dropTempDB)

	dbTemp, err := openDB(ctx, dbCfg)
	if err != nil {
		return Config{}, nil, err
	}
	defer onErr(dbTemp.Close)

	if dbCfg.User == "" {
		dbCfg.User = os.Getenv("PGUSER")
	}
	sqlCreateSchema := fmt.Sprintf("CREATE SCHEMA IF NOT EXISTS AUTHORIZATION %s", pq.QuoteIdentifier(dbCfg.User))
	_, err = dbTemp.ExecContext(ctx, sqlCreateSchema) //nolint:gosec // pq.QuoteIdentifier ensures safe identifier quoting.
	if err != nil {
		return Config{}, nil, fmt.Errorf("failed to create schema in temporary db: %w", err)
	}

	err = dbTemp.Close()
	if err != nil {
		return Config{}, nil, err
	}

	cleanup = func() error {
		return errors.Join(dropTempDB(), db.Close())
	}
	return dbCfg, cleanup, nil
}

// openDB returns opened and available db.
func openDB(ctx context.Context, dbCfg Config) (*sql.DB, error) {
	// Driver ignores deadline of ctx while waiting for a reply of the server.
	deadline, ok := ctx.Deadline()
	switch {
	case ok && (dbCfg.ConnectTimeout == 0 || time.Until(deadline) < dbCfg.ConnectTimeout):
		dbCfg.ConnectTimeout = max(time.Until(deadline), 1)
	case dbCfg.ConnectTimeout == 0:
		dbCfg.ConnectTimeout = defaultConnectTimeout
	}

	db, err := sql.Open("pqx", dbCfg.FormatDSN())
	if err != nil {
		return nil, err
	}
	err = db.PingContext(ctx)
	if err != nil {
		return nil, errors.Join(err, db.Close())
	}
	return db, nil
}

// tempDBName returns dbName joined with suffix.
// If the result is too long then it replaces the beginning of suffix by a hash of the whole name:
// PostgreSQL would silently cut the end instead, so different names might become the same.
func tempDBName(dbName, suffix string) string {
	const maxLen = 63 // https://www.postgresql.org/docs/current/limits.html
	name := dbName + "_" + suffix
	if len(name) <= maxLen {
		return name
	}

	const hashLen = 12
	sum := sha256.Sum256([]byte(name))
	hash := hex.EncodeToString(sum[:])[:hashLen]
	dbName = dbName[:min(len(dbName), maxLen-len("__")-hashLen)]
	tailLen := min(len(suffix), maxLen-len("__")-hashLen-len(dbName))
	name = dbName + "_" + hash + "_" + suffix[len(suffix)-tailLen:]
	return strings.ToValidUTF8(name, "") // A rune may be cut in the middle.
}
