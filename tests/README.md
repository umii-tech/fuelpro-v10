# Pump-Nigran test harness (local only)

These programs call the real handlers in `../api` against a **local** PostgreSQL.
They never contact a deployed site and must never be pointed at a real database:
they register organisations, post shifts, payments and restores.

Each program carries a build tag so `go build ./..` and `go test ./...` in the
project root ignore this folder (it is its own module).

| File | Tag | What it proves |
|---|---|---|
| `audit.go` | `audit` | Strict negative and positive checks: subscription administration is closed to ordinary tenants and open only to the platform owner (`PLATFORM_EMAILS`), salary advance deduction and reversal exactly once, access control, data isolation between organisations and stations. |
| `e2e.go` | `e2e` | End-to-end regression: registration, stations, products, shifts, money, reports, backup and restore, permissions. |
| `v46.go` | `v46` | The fixes of the 2027-01-01 live retest: suspension is its own state (banner, 402 wording, payment requests stay open through the Vercel route name), extend lifts a suspension, one invoice number one purchase (plus the unique index), tenant 403 for every platform action, staff PIN hashed and locked, backup without secrets, restore round trip. Calls go through `/api/index?route=<name>` exactly as Vercel delivers them. |
| `speed.go` | `speed` | Timing only (no pass/fail): median and p95 of the two state reads on a business with a year of books, so two source versions can be compared. `DUMP=<file>` also writes the state answer for a byte comparison. |
| `serve.go` | `serve` | Serves `../public` and the API on `http://127.0.0.1:4173` for browser checks. |

## Run

You need Go and a PostgreSQL with an **empty** database. Build it from the schema
first, in file order (`schema.sql`, then every `0*.sql`), then:

```sh
export DATABASE_URL="host=127.0.0.1 port=5432 user=postgres dbname=pump_test sslmode=disable"
cd tests
go run -tags audit audit.go     # prints PASS/FAIL per check, ends with ALL PASS
go run -tags e2e e2e.go         # prints ok per check, ends with ALL PASS
go run -tags v46 v46.go         # the 2027-01-01 fixes, ends with ALL PASS
go run -tags speed speed.go     # timings of the state reads
```

Browser checks (Chromium, 320 and 390 px phones and a 1280x720 laptop) live outside the zip in the
phase report; the screens they look at are in the screenshots zip.

Both programs register their own organisations, so each needs a fresh database:
rebuild the schema between the two runs.

The server log lines such as `authorization: term refused for org 3: platform
owner only` are expected: they are the server-side record of each refused request.

## What these tests are not

They are fixture tests on a developer machine. They are not staging or production
proof. A release decision needs the same checks repeated against the deployed
staging URL with its own database, and that evidence recorded separately.
