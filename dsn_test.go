package pqx_test

import (
	"database/sql"
	"testing"
	"time"

	"github.com/powerman/check"

	"github.com/powerman/pqx"
)

func TestConfig(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		cfg       pqx.Config
		wantDSN   string
		wantURL   string
		wantPanic string
	}{
		{
			pqx.Config{},
			``,
			`postgres:///`,
			``,
		},
		{
			pqx.Config{
				DBName: "db", User: "u", Pass: "p", Host: "h", Port: 1,
				FallbackApplicationName: "a", ConnectTimeout: 2 * time.Second,
				SSLMode: pqx.SSLVerifyFull, SSLCert: "crt", SSLKey: "key", SSLRootCert: "ca",
				SearchPath:                      "public",
				DefaultTransactionIsolation:     sql.LevelSerializable,
				StatementTimeout:                1 * time.Second,
				LockTimeout:                     2 * time.Second,
				IdleInTransactionSessionTimeout: 3 * time.Second,
				Other:                           map[string]string{"a": "A", "b": "B"},
			},
			`dbname=db user=u password=p host=h port=1 ` +
				`fallback_application_name=a connect_timeout=2 ` +
				`sslmode=verify-full sslcert=crt sslkey=key sslrootcert=ca ` +
				`search_path=public default_transaction_isolation=serializable ` +
				`statement_timeout=1000 lock_timeout=2000 ` +
				`idle_in_transaction_session_timeout=3000 ` +
				`a=A b=B`,
			`postgres://u:p@h:1/db?a=A&b=B&connect_timeout=2&` +
				`default_transaction_isolation=serializable&` +
				`fallback_application_name=a&` +
				`idle_in_transaction_session_timeout=3000&lock_timeout=2000&` +
				`search_path=public&sslcert=crt&sslkey=key&sslmode=verify-full&` +
				`sslrootcert=ca&statement_timeout=1000`,
			``,
		},
		{
			pqx.Config{Pass: `' very \special `},
			`password=\'\ very\ \\special\ `,
			`postgres://:%27%20very%20%5Cspecial%20@/`,
			``,
		},
		{
			pqx.Config{Pass: "a\t\n\v\f\r\u0085\u00a0\u2003host=b"},
			"password=a\\\t\\\n\\\v\\\f\\\r\\\u0085\\\u00a0\\\u2003host=b",
			`postgres://:a%09%0A%0B%0C%0D%C2%85%C2%A0%E2%80%83host=b@/`,
			``,
		},
		{
			pqx.Config{ConnectTimeout: time.Second * 3 / 2},
			`connect_timeout=2`,
			`postgres:///?connect_timeout=2`,
			``,
		},
		{
			pqx.Config{ConnectTimeout: time.Second / 2},
			`connect_timeout=1`,
			`postgres:///?connect_timeout=1`,
			``,
		},
		{
			pqx.Config{ConnectTimeout: time.Second / 10},
			`connect_timeout=1`,
			`postgres:///?connect_timeout=1`,
			``,
		},
		{
			pqx.Config{SearchPath: `"$user", public`},
			`search_path="$user",\ public`,
			`postgres:///?search_path=%22%24user%22%2C+public`,
			``,
		},
		{
			pqx.Config{DefaultTransactionIsolation: sql.LevelDefault},
			``,
			`postgres:///`,
			``,
		},
		{
			pqx.Config{DefaultTransactionIsolation: sql.LevelReadUncommitted},
			`default_transaction_isolation=read\ uncommitted`,
			`postgres:///?default_transaction_isolation=read+uncommitted`,
			``,
		},
		{
			pqx.Config{DefaultTransactionIsolation: sql.LevelReadCommitted},
			`default_transaction_isolation=read\ committed`,
			`postgres:///?default_transaction_isolation=read+committed`,
			``,
		},
		{
			pqx.Config{DefaultTransactionIsolation: sql.LevelWriteCommitted},
			``, ``, `invalid.*Write Committed`,
		},
		{
			pqx.Config{DefaultTransactionIsolation: sql.LevelRepeatableRead},
			`default_transaction_isolation=repeatable\ read`,
			`postgres:///?default_transaction_isolation=repeatable+read`,
			``,
		},
		{
			pqx.Config{DefaultTransactionIsolation: sql.LevelSnapshot},
			``, ``, `invalid.*Snapshot`,
		},
		{
			pqx.Config{DefaultTransactionIsolation: sql.LevelSerializable},
			`default_transaction_isolation=serializable`,
			`postgres:///?default_transaction_isolation=serializable`,
			``,
		},
		{
			pqx.Config{DefaultTransactionIsolation: sql.LevelLinearizable},
			``, ``, `invalid.*Linearizable`,
		},
		{
			pqx.Config{StatementTimeout: time.Millisecond * 3 / 2},
			`statement_timeout=2`,
			`postgres:///?statement_timeout=2`,
			``,
		},
		{
			pqx.Config{StatementTimeout: time.Millisecond / 2},
			`statement_timeout=1`,
			`postgres:///?statement_timeout=1`,
			``,
		},
		{
			pqx.Config{LockTimeout: time.Millisecond * 3 / 2},
			`lock_timeout=2`,
			`postgres:///?lock_timeout=2`,
			``,
		},
		{
			pqx.Config{LockTimeout: time.Millisecond / 2},
			`lock_timeout=1`,
			`postgres:///?lock_timeout=1`,
			``,
		},
		{
			pqx.Config{IdleInTransactionSessionTimeout: time.Millisecond * 3 / 2},
			`idle_in_transaction_session_timeout=2`,
			`postgres:///?idle_in_transaction_session_timeout=2`,
			``,
		},
		{
			pqx.Config{IdleInTransactionSessionTimeout: time.Millisecond / 2},
			`idle_in_transaction_session_timeout=1`,
			`postgres:///?idle_in_transaction_session_timeout=1`,
			``,
		},
		{
			pqx.Config{Other: map[string]string{"a": ""}},
			``,
			`postgres:///`,
			``,
		},
		{
			pqx.Config{Other: map[string]string{"a": " "}},
			`a=\ `,
			`postgres:///?a=+`,
			``,
		},
		{
			pqx.Config{DBName: "db", Host: "/run/postgresql"},
			`dbname=db host=/run/postgresql`,
			`postgres:///db?host=%2Frun%2Fpostgresql`,
			``,
		},
		{
			pqx.Config{DBName: "db", Host: "/run/postgresql", Port: 1},
			`dbname=db host=/run/postgresql port=1`,
			`postgres:///db?host=%2Frun%2Fpostgresql&port=1`,
			``,
		},
		{
			pqx.Config{Host: "@abstract"},
			`host=@abstract`,
			`postgres:///?host=%40abstract`,
			``,
		},
		{
			pqx.Config{Host: "::1"},
			`host=::1`,
			`postgres:///?host=%3A%3A1`,
			``,
		},
		{
			pqx.Config{Host: "::1", Port: 1},
			`host=::1 port=1`,
			`postgres://[::1]:1/`,
			``,
		},
		{
			pqx.Config{Host: "fe80::1%eth0", Port: 1},
			`host=fe80::1%eth0 port=1`,
			`postgres://[fe80::1%25eth0]:1/`,
			``,
		},
		{
			pqx.Config{Host: "h1:1,h2", Port: 2},
			`host=h1:1,h2 port=2`,
			`postgres://h1:1,h2:2/`,
			``,
		},
	}
	for _, tc := range testCases {
		t.Run("", func(tt *testing.T) {
			tt.Parallel()
			t := check.Must(tt)
			if tc.wantPanic != "" {
				t.PanicMatch(func() { tc.cfg.FormatDSN() }, tc.wantPanic)
			} else {
				t.Equal(tc.cfg.FormatDSN(), tc.wantDSN)
				t.Equal(tc.cfg.FormatURL(), tc.wantURL)
				cfg, err := pqx.ParseURL(tc.wantURL)
				t.Nil(err)
				t.Equal(cfg.FormatURL(), tc.wantURL)
			}
		})
	}
}

func TestConfig_Clone(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	cfg := pqx.Config{DBName: "db", Other: map[string]string{"a": "1"}}
	clone := cfg.Clone()
	t.DeepEqual(clone, cfg)
	clone.Other["a"] = "2"
	t.Equal(cfg.Other["a"], "1")

	t.DeepEqual(pqx.Config{}.Clone(), pqx.Config{})
}

func TestConfig_Resolve(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	for _, cfg := range []pqx.Config{
		{},
		{Port: 65535, ConnectTimeout: 1, DefaultTransactionIsolation: sql.LevelSerializable},
		{SSLMode: "unknown", Other: map[string]string{"a": "A"}},
	} {
		got, err := cfg.Resolve()
		t.Nil(err)
		t.DeepEqual(got, cfg)
	}

	cfg := pqx.Config{Other: map[string]string{"a": "A"}}
	got, err := cfg.Resolve()
	t.Nil(err)
	got.Other["a"] = "B"
	t.Equal(cfg.Other["a"], "A")
}

func TestConfig_Resolve_error(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	tests := []struct {
		cfg  pqx.Config
		want string
	}{
		{pqx.Config{Port: -1}, `invalid Port.*: -1`},
		{pqx.Config{Port: 65536}, `invalid Port.*: 65536`},
		{pqx.Config{ConnectTimeout: -1}, `negative: ConnectTimeout: -1ns`},
		{pqx.Config{StatementTimeout: -1}, `negative: StatementTimeout: -1ns`},
		{pqx.Config{LockTimeout: -1}, `negative: LockTimeout: -1ns`},
		{pqx.Config{IdleInTransactionSessionTimeout: -1}, `negative: IdleInTransactionSessionTimeout: -1ns`},
		{pqx.Config{DefaultTransactionIsolation: sql.LevelSnapshot}, `DefaultTransactionIsolation: Snapshot`},
		{pqx.Config{Port: -1, LockTimeout: -1}, `(?s)Port.*LockTimeout`},
	}
	for _, tc := range tests {
		_, err := tc.cfg.Resolve()
		t.Match(err, tc.want)
	}
}

func TestParseURL(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	tests := []struct {
		url  string
		want pqx.Config
	}{
		{
			"postgresql://",
			pqx.Config{},
		},
		{
			"postgres://u%40x:p%2F%3A%25@[::1]:15432/a%2Fb",
			pqx.Config{DBName: "a/b", User: "u@x", Pass: "p/:%", Host: "::1", Port: 15432},
		},
		{
			"postgres://[::1]/db",
			pqx.Config{DBName: "db", Host: "::1"},
		},
		{
			"postgres://u:p@h:1/db?host=/run/postgresql&port=2&user=u2&password=p2&dbname=db2",
			pqx.Config{DBName: "db2", User: "u2", Pass: "p2", Host: "/run/postgresql", Port: 2},
		},
		{
			"postgres:///db?fallback_application_name=a&connect_timeout=2" +
				"&sslmode=verify-full&sslcert=crt&sslkey=key&sslrootcert=ca&search_path=public" +
				"&default_transaction_isolation=repeatable+read&statement_timeout=1000" +
				"&lock_timeout=2000&idle_in_transaction_session_timeout=3000&a=A",
			pqx.Config{
				DBName:                          "db",
				FallbackApplicationName:         "a",
				ConnectTimeout:                  2 * time.Second,
				SSLMode:                         pqx.SSLVerifyFull,
				SSLCert:                         "crt",
				SSLKey:                          "key",
				SSLRootCert:                     "ca",
				SearchPath:                      "public",
				DefaultTransactionIsolation:     sql.LevelRepeatableRead,
				StatementTimeout:                1 * time.Second,
				LockTimeout:                     2 * time.Second,
				IdleInTransactionSessionTimeout: 3 * time.Second,
				Other:                           map[string]string{"a": "A"},
			},
		},
		{
			"postgres:///?statement_timeout=1min&lock_timeout=0&default_transaction_isolation=x",
			pqx.Config{Other: map[string]string{
				"statement_timeout":             "1min",
				"lock_timeout":                  "0",
				"default_transaction_isolation": "x",
			}},
		},
	}
	for _, tc := range tests {
		cfg, err := pqx.ParseURL(tc.url)
		t.Nil(err, tc.url)
		t.DeepEqual(cfg, tc.want, tc.url)

		cfg, err = pqx.ParseURL(cfg.FormatURL())
		t.Nil(err, tc.url)
		t.DeepEqual(cfg, tc.want, tc.url)
	}
}

// Empty params are not in TestParseURL, because FormatURL omits them.
func TestParseURL_emptyParam(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	cfg, err := pqx.ParseURL("postgres://u:p@h/db?user=&a=")
	t.Nil(err)
	t.DeepEqual(cfg, pqx.Config{DBName: "db", Pass: "p", Host: "h", Other: map[string]string{"a": ""}})
}

func TestParseURL_error(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	const (
		wantPrefix   = "must begin with postgres:// or postgresql://"
		wantFragment = "# must be percent-encoded"
		wantUnclear  = "invalid host or port, or special characters in user, password, dbname or params"
		wantEncoding = "user, password and params must be percent-encoded"
		wantQuery    = "params must be separated by &"
		wantPort     = "port must be a number from 1 to 65535"
	)
	tests := []struct {
		url  string
		want string
	}{
		{"postgres://u:s3cret@h:port/db", `invalid port ":port" after host`},
		{"postgres://u:s3cret@h%zz/db", `invalid URL escape "%zz"`},
		{"postgres://u:s3cret/@h:port/db", wantUnclear},
		{"postgres://u:s3cret/@h/db", wantUnclear},
		{"postgres://u:s3cret?@h/db", wantUnclear},
		{"postgres://u:s3cret#@h/db", wantFragment},
		{"postgres://u:p@h:s3cret/@h/db", wantUnclear},
		{"postgres://u:s3cret\n@h/db", wantEncoding},
		{"postgres://u:%s3cret@h/db", wantEncoding},
		{"postgres://h:port/db?password=s3cret", `invalid port ":port" after host`},
		{"postgres://u:p@h:port/db?password=s3cret", `invalid port ":port" after host`},
		{"postgres://h:port/db?password=a@b:s3cret", wantUnclear},
		{"postgres://u:p@h:port/db?password=a@b:s3cret", wantUnclear},
		{"postgres://h:port/db?a=http://u:s3cret@h:port/", wantUnclear},
		{"postgres://h/a@%zz", wantUnclear},
		{"postgres://h/db?password=p#s3cret", wantFragment},
		{"postgres://h/db?password=p#%s3cret", wantFragment},
		{"postgres://h/db?password=s3cret#", wantFragment},
		{"postgres://h/db?password=s3cret\n", wantEncoding},
		{"postgres://h/db?password=s3cret%zz", wantQuery},
		{"postgres://u:s3cret@h/db?sslmode=verify-full;connect_timeout=5", wantQuery},
		{"postgres://u:s3cret@h/db?port=x", wantPort},
		{"postgres://u:s3cret@h/db?port=", wantPort},
		{"postgres://u:s3cret@h/db?port=-1", wantPort},
		{"postgres://u:s3cret@h/db?port=0", wantPort},
		{"postgres://u:s3cret@h/db?port=65536", wantPort},
		{"postgres://u:s3cret@h:0/db", wantPort},
		{"postgres://u:s3cret@h1,h2/db?port=1,2", wantPort},
		{"mysql://u:s3cret@h/db", wantPrefix},
		{"//u:s3cret@h/db", wantPrefix},
		{"postgres:h/db", wantPrefix},
		{"postgres:/u:%s3cret@h/db", wantPrefix},
		{"", wantPrefix},
	}
	for _, tc := range tests {
		_, err := pqx.ParseURL(tc.url)
		t.Match(err, tc.want, tc.url)
		t.NotMatch(err, "s3", tc.url)
	}
}

func TestParseURL_errorNumericPassword(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	_, err := pqx.ParseURL("postgres://u:123456/pass@h/db")
	t.Match(err, "port must be")
	t.NotMatch(err, "123456")
}
