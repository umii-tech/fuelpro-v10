# Go-live guide

## Install or upgrade
- New install: run `db/schema.sql`, `db/002_reversal.sql`, then `db/003_history.sql`.
- Upgrading from v4: back up, run only `db/003_history.sql`, deploy.
- After upgrading, enter the purchase cost of existing stock in Settings, or profit is not counted.
- Carriage and driver tip go to expenses from the purchase screen. Do not enter them again in a shift.
- Upgrading from v3: back up, run `db/002_reversal.sql` then `db/003_history.sql`, deploy.
- Udhaar saved before this upgrade is not linked to its shift, so do not reverse those old shifts.

## Before real use
- [ ] Long random `APP_KEY`, known only to the owner. Changing it ends owner sessions.
- [ ] Database backups on (point-in-time recovery). Restore one backup to a test database.
- [ ] Separate test database for Vercel preview deployments.
- [ ] Rates, opening stock and meter readings checked against the physical station.
- [ ] One PIN per person, never shared.
- [ ] Settle every open shift **before** changing a rate: a shift is priced at the rate in force when saved.

## Pilot: 14 days, one station
Keep the paper register. Compare litres, cash and udhaar every day. Move to the next station only after differences are explained.

## اسٹاف کے لیے ہدایات
1. اپنی Staff ID اور PIN سے لاگ اِن کریں۔
2. شفٹ ختم ہونے پر Shift Wizard کھولیں اور ہر نوزل کی آخری ریڈنگ لکھیں۔
3. ادھار، وصولی اور خرچہ درج کریں۔
4. کیش خود گن کر اصل رقم لکھیں۔
5. غلطی ہو جائے تو منیجر کو بتائیں۔ دوسری شفٹ بنا کر غلطی ٹھیک نہ کریں۔
6. کام ختم ہو تو Sign out کریں۔

## Upgrade to v6
Back up, run only `db/004_money.sql`, then deploy at once. Then, as owner, open Accounts in each business and enter opening udhaar, supplier payables and cash, bank and digital balances. Enter balances as of the upgrade, not including shifts already saved in udhaar.

## Upgrade to v7
1. Back up. Set `PLATFORM_EMAILS` (your email) and keep `APP_KEY` (now only the setup key).
2. Run `db/005_saas.sql`, deploy at once.
3. Register on the site with your email and the setup key. Then run once in SQL: `UPDATE owners SET org_id=1 WHERE email=lower('you@example.com');` with your email, so you see your existing stations.
The old owner-key sign-in no longer works.

## Upgrade to v8 (email, reports, backup)
1. Back up. Run `db/006_email.sql`.
2. Create a free Brevo account, verify a sender address, create an API key.
3. Vercel env: `BREVO_API_KEY`, `MAIL_FROM` (the verified sender), `APP_URL` (your https address, no trailing slash). Deploy.
4. Without these three, new accounts are not email-verified and "Forgot password" is off.
5. Register a test account and reset its password before inviting anyone.

Backup download is an export for your records. There is no in-app restore: use your database provider's point-in-time restore. Very large data may exceed Vercel's response limit.

## Upgrade to v9
Back up, run `db/007_ops.sql`, deploy at once. Set tank capacity under Operations. The project now has 12 API functions; check your Vercel plan function limit.

## Upgrade to v10
Back up, run `db/008_pos.sql`, deploy at once. Lube product sales are now entered in POS, not in Shift Wizard. POS cash posts straight to the cash account. Settle or reject any pending Lube shift before upgrading.

## New install
Run `db/schema.sql`, then every `db/0*.sql` file in number order.

## Upgrade to v13
Back up, run `db/009_fixes.sql` (safe to repeat), deploy at once. From v10: run 009 only if 008 is already applied.

## v14
No database change after 009. Replace the whole project, including public/app.js AND public/app.css. After deploy the footer must show v14; if it does not, the old build is still live.

## v18
Back up, run `db/010_actor.sql` FIRST (safe to repeat), then deploy. The Reports screen fails without it. Footer must show v18.

## v21: restore
No migration. Backups made before v21 lack attendance, tank dips and meter resets: take a new one.
Restore only into a new empty database (run schema.sql and every db/0*.sql first), with `tools/restore.py`. Then register, run `UPDATE owners SET org_id=<old org id> WHERE email=...;`, and set every staff PIN again.

## Upgrade to v26
Back up, run `db/011_reorder.sql` (safe to repeat), deploy at once. Footer must show v26.
New in this version:
- Reports: profit and loss and a product-by-product breakdown for the chosen date range, with CSV export.
- Dashboard: a 14-day sales chart. Each day's variance is in the bar tooltip.
- Accounts: record an expense paid outside a shift (bank charges, repairs) straight from cash, bank, digital or safe.
- Settings: set a low stock level per product; Stock flags products at or below it.
- Customers: a WhatsApp reminder button on a customer's page (needs a phone number saved).
- Install to the home screen (PWA): after one visit with signal, the app opens offline from cache.
Entering a product again with the same name keeps the rate but re-enters the low stock level, so set it again if you leave it empty.

## Upgrade to v27
No database change, no migration. Deploy at once. Footer must show v27.
Defect fixes only, no new features:
- Every clock shown is Pakistan time (Asia/Karachi); server data was always stored correctly.
- KPI cards that can break down are clickable and the drill-down rows add up to the card total.
- Credit and recovery table: recoveries show as a positive amount with the running balance per row.
- Owner actions show as "Owner" everywhere (audit trail, dips, meter resets, rate changes, POS report) instead of the login email.
- Negative variance is red in every table; money keeps the "Rs. 48,654" comma format and shows paisa only when it exists.
- Today's chips show the unit, e.g. "Petrol Rs. 306/L".
- Owner dashboard and station dashboard have different icons; empty tables have an icon, a clear line and where useful a button.
- Desktop forms are capped at a readable width instead of stretching full width.
- Shift Wizard: Save stays off with a reason until a salesman is chosen, and amount rows without a name are flagged as not counted.
- POS shows live price, stock left and cart total, and Counter sale stays off on an empty cart.
- Customer and supplier ledgers show a running balance column; tables state their units (L / kg / pcs).
- History is headed "History", the Reverse button is smaller and badges no longer stretch full width.
- Reports search fields carry visible labels, export buttons sit inside their card, "Approved by" says "Not approved" when empty.
- Labels are capitalised (Trial, Transfer, Counter sale, Office expense); salary Rs. 0 warns before saving.
- A timed-out request says so with a retry screen instead of hanging.

## Upgrade to v28
1. **Back up first**, then run `db/012_v28.sql` once (safe to repeat), and deploy at once. Footer must show v28.
2. What the migration does: staff advances stop counting as an expense (past advance rows are removed from expenses; cash history is unchanged), a staff loan table is added, purchases remember the cost before and after each delivery, every station gets a Station Code and every staff member gets a new random five-digit Staff ID.
3. **Staff sign in differently now: Station Code + Staff ID + PIN.** The Station Code is on Settings and the Staff IDs are on the Staff page. Tell every staff member their new Staff ID before they next sign in.
4. Backup restore is now in the app: Settings (owner) → Restore a backup into this business. It only works while the business has no stations, so it never overwrites anything, and it asks for the business name to confirm. Files above Vercel's 4.5 MB request limit cannot be uploaded; use `tools/restore.py` for those.

Who may do what (decided and applied in v28):
- Owner: everything, including backups, restore, station code, staff loans, opening balances, udhaar limits, meter resets, password.
- Manager: Shift Wizard, approvals, POS, Accounts (transfers, supplier payments, customer receipts, office expenses), stock, purchases, History, Reports, Operations (dips, capacity, attendance), customers, suppliers, staff profiles of salesmen, and Settings for products, rates, nozzles and the cash variance limit. No backup, restore, station code, loans, opening balances, udhaar limits, meter resets or password.
- Salesman: own Shift Wizard, POS, own record and own PIN. Costs, salaries and profit are never sent to a salesman's browser.

Urdu: there is no Urdu option. The one Urdu message was replaced with English.

## Upgrade to v29
1. **Back up first**, then run `db/013_v29.sql` once (safe to repeat), and deploy at once. Footer must show v29.
2. The deployment still has exactly twelve API functions (Vercel Hobby limit); restore is reached through `POST /api/report`.
3. Remaining salary now follows one rule on every screen: **Remaining salary = salary − advances this month − salary already paid this month**. A salary payment or advance above the remaining salary is refused with the reason. A retried payment (same request reference) is answered as "already saved" and never posted twice. The owner can reverse a salary or advance payment from the Staff page; it is put back exactly once.
4. Station switching shows a loading screen with the new business name immediately; data that names another business is never shown.

### Permission matrix (enforced on the server for every request)
| Action | Owner | Manager | Salesman |
|---|---|---|---|
| Shift entry (own business) | yes | yes, posts at once | yes, goes for approval |
| Approve / reject / send back shifts | yes | yes (not own shift; old dates owner only) | no |
| POS sale, return | yes | yes | sale, within discount limit |
| Office expense, transfer, supplier payment, customer receipt | yes | yes | no |
| Opening balances, udhaar limit, station rename, station code | yes | no | no |
| Products, rates, nozzles, cash variance limit | yes | yes | no |
| Rate change history | recorded with the actor | recorded with the actor | not visible |
| Meter reset | yes | no | no |
| Purchases, stock, dips, capacity, attendance | yes | yes | no |
| Customers, suppliers, staff profiles of salesmen | yes | yes | no |
| Salary and advance payments | yes | yes (not to themselves) | no |
| Reverse a salary or advance payment, staff loans | yes | no | no |
| Backup download, restore, change password | yes | no | no |
| Costs, salaries, profit, History, Reports | yes | yes | never sent to the browser |
| Subscription admin (unlock, extend, suspend, decide) | platform owner only | no | no |

A manager's scope is the one business (Fuel, CNG or Lube) their staff profile belongs to; a salesman's scope is their own shifts and sales in that business.

## v34: bank and digital account select
1. Back up. Run `db/014_accounts.sql` BEFORE deploying (safe to repeat), then deploy. Footer must show v34.
2. Owner: Accounts > Add a bank or digital account, in each business. Without one, a shift with a bank or digital amount cannot be saved.
3. To move old general balances into a named account, use Transfer between accounts.
Not covered yet: POS sales, salary, loans and purchase charges still use the general account.

## v35: notifications
No database change after 014. Deploy; footer must show v35. Bell checks every 30 seconds while the app is open (it is not a phone push notification). Read marks and sound setting are kept per device.

## Upgrade to v36
Back up, run `db/015_contacts.sql` FIRST, then deploy. The new code reads the email column and fails without it.

## v38
No new migration. For world oil prices, get a free key at eia.gov/opendata and add `EIA_API_KEY` in Vercel environment variables, then redeploy.

## Upgrade to v40
Back up, run `db/016_salary_account.sql` (after 015) FIRST, then deploy.

## Upgrade to v43
Back up, run `db/017_licence.sql` (after 016) FIRST, then deploy.

## Upgrade to v44
Back up, run `db/018_suspend.sql` (after 017) FIRST, then deploy.

## Upgrade to v45
Back up, run `db/019_pos_account.sql` (after 018) FIRST, then deploy.

## Upgrade to v46: Pump-Nigran
1. Back up, run `db/020_v46.sql` (after 019). It adds indexes and refuses to finish if two purchases share one invoice number for the same supplier: it then lists them; keep the right one, remove the mistaken one by hand (its stock and supplier bill too), and run the file again. Safe to repeat.
2. Deploy the whole project, including `public/` (new icons, `app.js`, `premium.css`, `manifest.webmanifest`, `sw.js`). Footer must show **v46**.
3. On the phone, remove the old home-screen icon and add the app again (browser menu: Add to Home screen): Android keeps the old icon until then.
4. The app is called Pump-Nigran everywhere. New invoices: one invoice number is saved once per supplier and business; the purchase screen warns before saving and the server refuses a second copy.

## Upgrade to v47.9: cash short, late udhaar, handover
1. Back up (Settings, Download backup) and confirm the file opens. Take a database snapshot too: backups made by older builds do not contain late udhaar.
2. Check which migrations have run, then run the missing ones in order: `db/021` to `db/025`. All must finish BEFORE the deploy.
3. Deploy the whole project to staging. Footer, splash and service worker must all show v47.9.
4. Rollback: redeploy the previous build. The 025 changes only add a table and nullable columns, so the old build keeps working; if anything was assigned to staff receivable, reverse it first.
