package pqx_test

import (
	"log"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/powerman/check"
	"github.com/powerman/gotest/testinit"

	"github.com/powerman/pqx"
)

func TestMain(m *testing.M) { testinit.Main(m) }

// tempDB returns a new database which is dropped at the end of the test.
// It skips the test if integration tests with PostgreSQL are not enabled.
func tempDB(t *check.TB) *sqlx.DB {
	t.Helper()

	const envURL = "PQX_TEST_POSTGRES_URL"
	url := os.Getenv(envURL)
	if url == "" {
		t.Skip("set " + envURL + " to run this test, e.g. postgres://test:test@127.0.0.1:15432/gotest?sslmode=disable")
	}
	cfg, err := pqx.ParseURL(url)
	t.Nil(err, "bad "+envURL)
	if cfg.ConnectTimeout == 0 {
		cfg.ConnectTimeout = 3 * time.Second
	}
	type local struct{} // Used to get the import path of this package.
	suffix := reflect.TypeFor[local]().PkgPath() + "." + t.Name()
	db, cleanup, err := pqx.EnsureTempDB(log.New(t.Output(), "", 0), suffix, cfg)
	t.Nil(err, "is PostgreSQL from "+envURL+" running and ready?")
	t.Cleanup(cleanup)
	return sqlx.NewDb(db, "pqx")
}
