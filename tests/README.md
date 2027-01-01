# FuelPro test harness (local only)

These programs call the real handlers in `../api` against a **local** PostgreSQL.
They never contact a deployed site and must never be pointed at a real database:
they register organisations, post shifts, payments and restores.

Each program carries a build tag so `go build ./..` and `go test ./...` in the
project root ignore this folder (it is its own module).

| File | Tag | What it proves |
|---|---|---|
| `audit.go` | `audit` | Strict negative and positive checks: subscription administration is closed to ordinary tenants and open only to the platform owner (`PLATFORM_EMAILS`), salary advance deduction and reversal exactly once, access control, data isolation between organisations and stations. |
| `e2e.go` | `e2e` | End-to-end regression: registration, stations, products, shifts, money, reports, backup and restore, permissions. |
| `serve.go` | `serve` | Serves `../public` and the API on `http://127.0.0.1:4173` for browser checks. |

## Run

You need Go and a PostgreSQL with an **empty** database. Build it from the schema
first, in file order (`schema.sql`, then every `0*.sql`), then:

```sh
export DATABASE_URL="host=127.0.0.1 port=5432 user=postgres dbname=fuelpro_test sslmode=disable"
cd tests
go run -tags audit audit.go     # prints PASS/FAIL per check, ends with ALL PASS
go run -tags e2e e2e.go         # prints ok per check, ends with ALL PASS
```

Both programs register their own organisations, so each needs a fresh database:
rebuild the schema between the two runs.

The server log lines such as `authorization: term refused for org 3: platform
owner only` are expected: they are the server-side record of each refused request.

## What these tests are not

They are fixture tests on a developer machine. They are not staging or production
proof. A release decision needs the same checks repeated against the deployed
staging URL with its own database, and that evidence recorded separately.
