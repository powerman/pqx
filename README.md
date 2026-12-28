# pqx

[![License MIT](https://img.shields.io/badge/license-MIT-royalblue.svg)](LICENSE)
[![Go version](https://img.shields.io/github/go-mod/go-version/powerman/pqx?color=blue)](https://go.dev/)
[![Test](https://img.shields.io/github/actions/workflow/status/powerman/pqx/test.yml?label=test)](https://github.com/powerman/pqx/actions/workflows/test.yml)
[![Coverage Status](https://raw.githubusercontent.com/powerman/pqx/gh-badges/coverage.svg)](https://github.com/powerman/pqx/actions/workflows/test.yml)
[![Release](https://img.shields.io/github/v/release/powerman/pqx?color=blue)](https://github.com/powerman/pqx/releases/latest)
[![Go Reference](https://pkg.go.dev/badge/github.com/powerman/pqx.svg)](https://pkg.go.dev/github.com/powerman/pqx)

![Linux | amd64 arm64 armv7 ppc64le s390x riscv64](https://img.shields.io/badge/Linux-amd64%20arm64%20armv7%20ppc64le%20s390x%20riscv64-royalblue)
![macOS | amd64 arm64](https://img.shields.io/badge/macOS-amd64%20arm64-royalblue)
![Windows | amd64 arm64](https://img.shields.io/badge/Windows-amd64%20arm64-royalblue)

Helpers for use with Go Postgres driver [github.com/lib/pq](https://github.com/lib/pq).

## Test

Integration tests are skipped
unless `PQX_TEST_POSTGRES_URL` is set to the URL of a PostgreSQL server
whose user is allowed to create databases.

To run them with PostgreSQL from `docker-compose.yml`,
create `mise.local.toml` with any free port:

```toml
[env]
_pqx_postgres_addr_port = '15432'
PQX_TEST_POSTGRES_URL = 'postgres://{{env._pqx_postgres_auth_login}}:{{env._pqx_postgres_auth_pass}}@127.0.0.1:{{env._pqx_postgres_addr_port}}/{{env._pqx_postgres_db_name}}?sslmode=disable'
```

and start PostgreSQL:

```bash
mise x -- docker compose up -d
```
