package pqx

import (
	"cmp"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"math"
	"net/netip"
	urlpkg "net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

var (
	errURLPrefix   = errors.New("it must begin with postgres:// or postgresql://")
	errURLFragment = errors.New("# must be percent-encoded")
	errURLUnclear  = errors.New("invalid host or port, or special characters in user, password, dbname or params are not percent-encoded")
	errURLEncoding = errors.New("special characters in user, password and params must be percent-encoded")
	errURLQuery    = errors.New("params must be separated by &, and special characters in them must be percent-encoded")
	errPort        = errors.New("port must be a number from 1 to 65535")
)

var (
	errConfigPort      = errors.New("invalid Port, it must be from 0 to 65535")
	errConfigTimeout   = errors.New("timeout must not be negative")
	errConfigIsolation = errors.New("unsupported DefaultTransactionIsolation")
)

var (
	// An @ after the host is either part of the path or a param,
	// or the end of a password which contains an unencoded slash or question mark,
	// so it is unclear which part of the URL is wrong.
	reURLUnclear = regexp.MustCompile(`(?s)//[^/?]*[/?].*@`)
	// Parts of a URL which may contain a password: userinfo and params.
	reURLSecrets = regexp.MustCompile(`(?s)(//)[^/?]*@|[?].*`)
)

// Chars which must be escaped in a value of DSN.
// They include everything matched by [unicode.IsSpace], because it ends a value for lib/pq.
var reDSNSpecial = regexp.MustCompile(`[\\'\s\v\x{85}\p{Z}]`)

// SSLMode determines whether or with what priority a secure SSL TCP/IP
// connection will be negotiated with the server..
type SSLMode string

// SSL modes.
const (
	SSLDisable    SSLMode = "disable"     // Only try a non-SSL connection.
	SSLRequire    SSLMode = "require"     // Only try an SSL connection. If a root CA file is present, verify the certificate in the same way as if verify-ca was specified.
	SSLVerifyCA   SSLMode = "verify-ca"   // Only try an SSL connection, and verify that the server certificate is issued by a trusted certificate authority (CA).
	SSLVerifyFull SSLMode = "verify-full" // Only try an SSL connection, verify that the server certificate is issued by a trusted CA and that the requested server host name matches that in the certificate.
)

// Config described connection parameters for github.com/lib/pq.
type Config struct {
	DBName                          string
	User                            string
	Pass                            string
	Host                            string
	Port                            int
	FallbackApplicationName         string
	ConnectTimeout                  time.Duration // Round to seconds.
	SSLMode                         SSLMode
	SSLCert                         string             // PEM file path.
	SSLKey                          string             // PEM file path.
	SSLRootCert                     string             // PEM file path.
	SearchPath                      string             // Specifies the order in which schemas are searched.
	DefaultTransactionIsolation     sql.IsolationLevel // One of: LevelDefault, LevelReadUncommitted, LevelReadCommitted, LevelRepeatableRead, LevelSerializable.
	StatementTimeout                time.Duration      // Round to milliseconds.
	LockTimeout                     time.Duration      // Round to milliseconds.
	IdleInTransactionSessionTimeout time.Duration      // Round to milliseconds.
	Other                           map[string]string  // Any other parameters from https://www.postgresql.org/docs/current/runtime-config-client.html.
}

// ParseURL parses a URL like postgres://user:pass@host:port/dbname?param=value.
//
// The params user, password, host, port and dbname override the same parts of the URL
// (e.g. postgres:///dbname?host=/run/postgresql connects through a unix socket).
//
// A param without a field in Config is added to Other.
// So is a timeout which is not a positive integer (e.g. statement_timeout=1min),
// and an unknown default_transaction_isolation.
//
// The returned error does not include user, password and params of the URL.
func ParseURL(rawURL string) (Config, error) {
	if !strings.HasPrefix(rawURL, "postgres://") && !strings.HasPrefix(rawURL, "postgresql://") {
		return Config{}, fmt.Errorf("failed to parse URL: %w", errURLPrefix)
	}
	u, err := parseSecretURL(rawURL)
	if err != nil {
		return Config{}, fmt.Errorf("failed to parse URL: %w", err)
	}

	params, err := urlpkg.ParseQuery(u.RawQuery)
	if err != nil {
		// Do not wrap err: it may contain part of the password param.
		return Config{}, fmt.Errorf("failed to parse URL: %w", errURLQuery)
	}

	var c Config
	c.DBName = strings.TrimPrefix(u.Path, "/")
	c.User = u.User.Username()
	c.Pass, _ = u.User.Password()
	c.Host = u.Hostname()
	// Port goes through params to be validated in the same way: url.Parse accepts any digits.
	if u.Port() != "" && !params.Has("port") {
		params.Set("port", u.Port())
	}
	for k := range params {
		err := setParam(&c, k, params.Get(k))
		if err != nil {
			return Config{}, fmt.Errorf("failed to parse URL: %w", err)
		}
	}
	return c, nil
}

// parseSecretURL is like [urlpkg.Parse], but its error does not contain the password.
//
// The original error contains the URL, and even its cause may contain part of the password
// (e.g. the password "a/b" results in `invalid port ":a" after host`),
// so the returned error is the one for the same URL
// without the parts which may contain a password.
//
// It does not accept a fragment, because this is actually the rest of a password
// or another value which contains an unencoded hash.
func parseSecretURL(rawURL string) (*urlpkg.URL, error) {
	if strings.Contains(rawURL, "#") {
		return nil, errURLFragment
	}
	u, err := urlpkg.Parse(rawURL)
	if err == nil {
		return u, nil
	}
	if reURLUnclear.MatchString(rawURL) {
		return nil, errURLUnclear
	}
	_, err = urlpkg.Parse(reURLSecrets.ReplaceAllString(rawURL, "$1"))
	if err == nil {
		return nil, errURLEncoding
	}
	return nil, err
}

// Clone returns a deep copy of c.
func (c Config) Clone() Config {
	c.Other = maps.Clone(c.Other)
	return c
}

// Resolve returns a validated deep copy of c.
//
// It does not apply defaults, because they belong to the driver and the server.
// For the same reason it does not validate SSLMode and Other.
func (c Config) Resolve() (Config, error) {
	c = c.Clone()

	var err error
	if c.Port < 0 || c.Port > math.MaxUint16 {
		err = errors.Join(err, fmt.Errorf("%w: %d", errConfigPort, c.Port))
	}
	for _, timeout := range []struct {
		name  string
		value time.Duration
	}{
		{"ConnectTimeout", c.ConnectTimeout},
		{"StatementTimeout", c.StatementTimeout},
		{"LockTimeout", c.LockTimeout},
		{"IdleInTransactionSessionTimeout", c.IdleInTransactionSessionTimeout},
	} {
		if timeout.value < 0 {
			err = errors.Join(err, fmt.Errorf("%w: %s: %s", errConfigTimeout, timeout.name, timeout.value))
		}
	}
	if _, ok := formatIsolation(c.DefaultTransactionIsolation); !ok {
		err = errors.Join(err, fmt.Errorf("%w: %s", errConfigIsolation, c.DefaultTransactionIsolation))
	}
	return c, err
}

// FormatDSN returns dataSourceName string with properly escaped
// connection parameters suitable for [sql.Open].
// Use [Config.FormatURL] only for tools which require a URL.
//
// It panics if DefaultTransactionIsolation is not supported.
// Use [Config.Resolve] to validate c first.
func (c Config) FormatDSN() string {
	// Borrowed from pq.ParseURL.
	var kvs []string
	accrue := func(k, v string) {
		if v != "" {
			kvs = append(kvs, k+"="+reDSNSpecial.ReplaceAllString(v, `\$0`))
		}
	}

	accrue("dbname", c.DBName)
	accrue("user", c.User)
	accrue("password", c.Pass)
	accrue("host", c.Host)
	if c.Port > 0 {
		accrue("port", strconv.Itoa(c.Port))
	}
	for _, kv := range c.options() {
		accrue(kv[0], kv[1])
	}

	return strings.Join(kvs, " ")
}

// FormatURL returns connection URL for tools which do not support DSN.
// It is also suitable for [sql.Open], but prefer [Config.FormatDSN] there.
//
// It panics if DefaultTransactionIsolation is not supported.
// Use [Config.Resolve] to validate c first.
func (c Config) FormatURL() string {
	var u urlpkg.URL
	u.Scheme = "postgres"

	if c.Pass != "" {
		u.User = urlpkg.UserPassword(c.User, c.Pass)
	} else if c.User != "" {
		u.User = urlpkg.User(c.User)
	}
	u.Path = "/" + c.DBName

	v := make(urlpkg.Values)
	if c.isHostParam() {
		v.Set("host", c.Host)
		if c.Port > 0 {
			v.Set("port", strconv.Itoa(c.Port))
		}
	} else {
		u.Host = formatHostPort(c.Host, c.Port)
	}
	for _, kv := range c.options() {
		v.Set(kv[0], kv[1])
	}
	u.RawQuery = v.Encode()

	return u.String()
}

// isHostParam reports whether FormatURL must output Host as a param.
//
// A unix socket is not valid as the host of a URL.
//
// An IPv6 address without a port is valid there, but lib/pq (v1.12.3) has a bug:
// it keeps the brackets of such an address, so it fails to connect to "[[::1]]:5432".
func (c Config) isHostParam() bool {
	return strings.ContainsAny(c.Host, "/@") || (isIPv6(c.Host) && c.Port <= 0)
}

// formatHostPort differs from [net.JoinHostPort]: the port is optional,
// and host may be a list (e.g. "h1:1,h2"), which must not be enclosed in brackets.
func formatHostPort(host string, port int) string {
	if isIPv6(host) {
		host = "[" + host + "]"
	}
	if port > 0 {
		host += ":" + strconv.Itoa(port)
	}
	return host
}

func isIPv6(host string) bool {
	addr, err := netip.ParseAddr(host)
	return err == nil && addr.Is6()
}

func (c Config) options() [][2]string {
	opts := make([][2]string, 0)
	accrue := func(k, v string) {
		if v != "" {
			opts = append(opts, [2]string{k, v})
		}
	}
	accrue("fallback_application_name", c.FallbackApplicationName)
	accrue("connect_timeout", timeoutSeconds(c.ConnectTimeout))
	accrue("sslmode", string(c.SSLMode))
	accrue("sslcert", c.SSLCert)
	accrue("sslkey", c.SSLKey)
	accrue("sslrootcert", c.SSLRootCert)
	accrue("search_path", c.SearchPath)
	isolation, ok := formatIsolation(c.DefaultTransactionIsolation)
	if !ok {
		panic(fmt.Sprintf("invalid DefaultTransactionIsolation: %s", c.DefaultTransactionIsolation))
	}
	accrue("default_transaction_isolation", isolation)
	accrue("statement_timeout", timeoutMilliseconds(c.StatementTimeout))
	accrue("lock_timeout", timeoutMilliseconds(c.LockTimeout))
	accrue("idle_in_transaction_session_timeout", timeoutMilliseconds(c.IdleInTransactionSessionTimeout))

	off := len(opts)
	for k, v := range c.Other {
		accrue(k, v)
	}
	slices.SortFunc(opts[off:], func(a, b [2]string) int { return cmp.Compare(a[0], b[0]) }) // For testing.

	return opts
}

//nolint:gocyclo,funlen,cyclop // Flat list of params.
func setParam(c *Config, k, v string) (err error) {
	known := true
	switch k {
	case "dbname":
		c.DBName = v
	case "user":
		c.User = v
	case "password":
		c.Pass = v
	case "host":
		c.Host = v
	case "port":
		c.Port, err = parsePort(v)
	case "fallback_application_name":
		c.FallbackApplicationName = v
	case "connect_timeout":
		c.ConnectTimeout, known = parseTimeout(v, time.Second)
	case "sslmode":
		c.SSLMode = SSLMode(v)
	case "sslcert":
		c.SSLCert = v
	case "sslkey":
		c.SSLKey = v
	case "sslrootcert":
		c.SSLRootCert = v
	case "search_path":
		c.SearchPath = v
	case "default_transaction_isolation":
		c.DefaultTransactionIsolation, known = parseIsolation(v)
	case "statement_timeout":
		c.StatementTimeout, known = parseTimeout(v, time.Millisecond)
	case "lock_timeout":
		c.LockTimeout, known = parseTimeout(v, time.Millisecond)
	case "idle_in_transaction_session_timeout":
		c.IdleInTransactionSessionTimeout, known = parseTimeout(v, time.Millisecond)
	default:
		known = false
	}
	if !known {
		if c.Other == nil {
			c.Other = make(map[string]string)
		}
		c.Other[k] = v
	}
	return err
}

// parsePort does not include s in the error, because it may be part of the password:
// postgres://u:123456/pass@h/db is a valid URL with port 123456.
func parsePort(s string) (int, error) {
	port, err := strconv.ParseUint(s, 10, 16)
	if err != nil || port == 0 {
		return 0, errPort
	}
	return int(port), nil
}

func parseIsolation(s string) (_ sql.IsolationLevel, ok bool) {
	switch s {
	case "read uncommitted":
		return sql.LevelReadUncommitted, true
	case "read committed":
		return sql.LevelReadCommitted, true
	case "repeatable read":
		return sql.LevelRepeatableRead, true
	case "serializable":
		return sql.LevelSerializable, true
	default:
		return sql.LevelDefault, false
	}
}

func formatIsolation(level sql.IsolationLevel) (_ string, ok bool) {
	switch level {
	case sql.LevelDefault:
		return "", true
	case sql.LevelReadUncommitted:
		return "read uncommitted", true
	case sql.LevelReadCommitted:
		return "read committed", true
	case sql.LevelRepeatableRead:
		return "repeatable read", true
	case sql.LevelSerializable:
		return "serializable", true
	default:
		return "", false
	}
}

// parseTimeout does not accept 0, which disables a timeout set on the server,
// because 0 in a field of Config means that the param is not set.
func parseTimeout(s string, unit time.Duration) (_ time.Duration, ok bool) {
	n, err := strconv.ParseInt(s, 10, 32)
	if err != nil || n <= 0 {
		return 0, false
	}
	return time.Duration(n) * unit, true
}

func timeoutSeconds(t time.Duration) string {
	switch {
	case t == 0:
		return ""
	case 0 < t && t < time.Second:
		return "1"
	default:
		return strconv.Itoa(int(t.Round(time.Second).Seconds()))
	}
}

func timeoutMilliseconds(t time.Duration) string {
	switch {
	case t == 0:
		return ""
	case 0 < t && t < time.Millisecond:
		return "1"
	default:
		return strconv.Itoa(int(t.Round(time.Millisecond) / time.Millisecond))
	}
}
