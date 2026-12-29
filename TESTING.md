# Testing

Integration tests are skipped
unless `PQX_TEST_POSTGRES_URL` is set to the URL of a PostgreSQL server
whose user is allowed to create databases.

To run them with PostgreSQL from `docker-compose.yml`:

1. Install [mise](https://mise.jdx.dev/getting-started.html).
2. Add `mise.local.toml` to your global git ignore (by default it is `~/.config/git/ignore`),
   because this file contains only your own settings.
3. Create `mise.local.toml` with any free port:

   ```toml
   [env]
   _pqx_postgres_addr_port = '15432'
   PQX_TEST_POSTGRES_URL = 'postgres://{{env._pqx_postgres_auth_login}}:{{env._pqx_postgres_auth_pass}}@127.0.0.1:{{env._pqx_postgres_addr_port}}/{{env._pqx_postgres_db_name}}?sslmode=disable'
   ```

4. Start PostgreSQL:

   ```bash
   mise x -- docker compose up -d
   ```
