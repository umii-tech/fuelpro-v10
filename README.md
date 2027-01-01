# Pump-Nigran (Go + Tailwind + PostgreSQL, Vercel)
1. Follow "Install or upgrade" in GO_LIVE.md to set up the database.
2. Push to GitHub and import into Vercel (preset: Other).
3. Env vars: `DATABASE_URL` (pooled, sslmode=require) and `APP_KEY` (owner key, long and random).
4. Sign in as owner, add a station, then products, nozzles and staff (note each Staff ID).

Salary payments are recorded separately from shift cash: do not also enter them as shift expenses.
Test: `go test ./...`
CSS: `npx tailwindcss@3.4.17 -i tw.css -o public/app.css --content "public/*.{html,js}" --minify`
