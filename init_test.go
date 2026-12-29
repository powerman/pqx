package pqx_test

import (
	"os"
	"testing"

	"github.com/powerman/check"
	"github.com/powerman/gotest/testinit"

	"github.com/powerman/pqx"
)

func TestMain(m *testing.M) { testinit.Main(m) }

const envURL = "PQX_TEST_POSTGRES_URL"

// testConfig returns config of the PostgreSQL server for integration tests.
// It skips the test if integration tests with PostgreSQL are not enabled.
func testConfig(t *check.TB) pqx.Config {
	t.Helper()

	url := os.Getenv(envURL)
	if url == "" {
		t.Skip("set " + envURL + " to run this test, e.g. postgres://test:test@127.0.0.1:15432/gotest?sslmode=disable")
	}
	cfg, err := pqx.ParseURL(url)
	t.Nil(err, "bad "+envURL)
	return cfg
}
