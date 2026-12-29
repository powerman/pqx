package pqx_test

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"github.com/powerman/check"

	"github.com/powerman/pqx"
)

func TestEnsureTempDB(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)
	cfg := testConfig(t)
	cfg.Other = map[string]string{"application_name": "test"}

	ctx, cancel := context.WithCancel(t.Context())
	tempCfg, cleanup, err := pqx.EnsureTempDB(ctx, t.Name(), cfg)
	t.Nil(err, "check "+envURL)
	want := cfg.Clone()
	want.DBName = tempCfg.DBName
	t.DeepEqual(tempCfg, want)
	t.HasPrefix(tempCfg.DBName, cfg.DBName+"_")
	t.Match(tempCfg.DBName, `_[0-9a-f]{12}_.*/pqx_test\.TestEnsureTempDB$`)
	tempCfg.Other["application_name"] = "other"
	t.Equal(cfg.Other["application_name"], "test")

	db := openDB(t, tempCfg)
	var dbName, schema string
	t.Nil(db.QueryRowContext(t.Context(), `SELECT current_database(), current_schema()`).Scan(&dbName, &schema))
	t.Equal(dbName, tempCfg.DBName)
	t.Equal(schema, cfg.User)

	cancel()
	t.Nil(cleanup())
	t.Match(openDB(t, tempCfg).PingContext(t.Context()), "does not exist")
}

func TestEnsureTempDB_exists(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)
	cfg := testConfig(t)

	tempCfg, cleanupOld, err := pqx.EnsureTempDB(t.Context(), t.Name(), cfg)
	t.Nil(err, "check "+envURL)
	_, err = openDB(t, tempCfg).ExecContext(t.Context(), `CREATE TABLE a (id INT)`)
	t.Nil(err)

	tempCfg, cleanup, err := pqx.EnsureTempDB(t.Context(), t.Name(), cfg)
	t.Nil(err, "check "+envURL)
	_, err = openDB(t, tempCfg).ExecContext(t.Context(), `CREATE TABLE a (id INT)`)
	t.Nil(err)

	t.Nil(cleanup())
	t.Match(cleanupOld(), "failed to drop temporary db: .* does not exist")
}

func TestEnsureTempDB_longName(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)
	cfg := testConfig(t)

	// Its DBName is so long that it must be shortened too.
	longCfg, cleanupLong, err := pqx.EnsureTempDB(t.Context(), t.Name(), cfg)
	t.Nil(err, "check "+envURL)
	t.Cleanup(func() { t.Nil(cleanupLong()) })

	long := strings.Repeat("x", 63)
	tests := []struct {
		cfg    pqx.Config
		suffix string
	}{
		{cfg, long + "a"},
		{cfg, long + "b"},
		{cfg, "a" + long},
		{cfg, "b" + long},
		{cfg, strings.Repeat("ы", 32)}, // Either this or the next one is cut inside a rune.
		{cfg, strings.Repeat("ы", 32) + "a"},
		{longCfg, "a"},
		{longCfg, "b"},
	}
	seen := make(map[string]bool)
	for _, tc := range tests {
		tempCfg, cleanup, err := pqx.EnsureTempDB(t.Context(), tc.suffix, tc.cfg)
		t.Nil(err, tc.suffix)
		t.Cleanup(func() { t.Nil(cleanup(), tc.suffix) })
		t.False(seen[tempCfg.DBName], tempCfg.DBName)
		seen[tempCfg.DBName] = true

		var dbName string
		t.Nil(openDB(t, tempCfg).QueryRowContext(t.Context(), `SELECT current_database()`).Scan(&dbName))
		t.Equal(dbName, tempCfg.DBName)
	}
}

func openDB(t *check.TB, cfg pqx.Config) *sql.DB {
	t.Helper()

	db, err := sql.Open("pqx", cfg.FormatDSN())
	t.Nil(err)
	t.Cleanup(func() { t.Nil(db.Close()) })
	return db
}
