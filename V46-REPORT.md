# Pump-Nigran v46 — report on the 2027-01-01 live retest

**Short version (Roman Urdu):** Aap ki list ke saare items par kaam hua hai. Naam har jagah
Pump-Nigran hai aur aap ka icon splash, sign-in, sidebar, drawer, favicon aur home-screen icon ban
gay hai. Suspend ka banner ab reload ke baghair aata aur jata hai, view-only mein har Save band hai,
licence ke dialogs batate hain ke kya badlega, duplicate invoice dobara save nahi hota, sidebar
laptop par scroll karta hai, attendance chhoti ho gayi, chart ke labels barhe hain, aur screens
cache se turant khulti hain. Sab pehle purane v45 par **failing** check se proof hua, phir v46 par
pass — counts neeche hain. **Ye final claim nahi hai:** asli gate aap ka phone test hai.

Scores aap ne diye the: Speed 5.5, Logo 3, Suspend 6, Licence 6, Security 7.5, UI/UX 8, Accuracy 8.5,
Functions 9, Isolation 9.5, Shift 9.5, Lube POS 9.5. Neeche har category ke liye likha hai ke kya
badla aur kya sirf aap ke phone par hi confirm ho sakta hai.

## 1. Your list, item by item

| Your item | What changed in v46 | Proof (v45 → v46) |
|---|---|---|
| **Naam aur icon**: Pump-Nigran everywhere; custom icon on loading, sidebar, favicon, home screen; broken logo gone | Name in browser title, splash, sign-in, sidebar, menu drawer, footer, mail subject and sender name, CSV header line, backup file name, web app manifest. Your uploaded picture became `icon-192/512`, a maskable version (navy background, so no launcher shape crops the pumps), `apple-touch-icon` and favicons. The hand-drawn sign-in picture (`station.svg`) is removed; the sign-in hero shows your icon with the name. | Browser: 15 checks (15 fail → 0) |
| **P1-1 Speed**: loading seconds, cached navigation inconsistent, save 5–10 s | After a save the app made three waits in a row (save → business list → screen). Now the business list and the screen arrive together in one round after the save. Every screen follows one rule: it opens at once from what this business last showed, can be used while the fresh answer arrives, and is redrawn only if that answer differs. After the first screen, the other screens of the business are read quietly in the background so their first visit opens at once too. On the server, the business read is one grouped pass per table instead of one subquery per person and per day, the caller is identified in one query instead of two, and six indexes were added. | Browser: 2 checks (2 → 0); database time of the business read 9.9 ms → 5.7 ms median on a year of test books; the answer is byte-for-byte the same as before |
| **P1-2 Suspend banner**: not shown without reload, stays after unsuspend | The app now learns the state from the server every 30 seconds and at once when a save is refused. The banner appears by itself when the platform owner suspends, and disappears by itself after Unsuspend. Extending a suspended business also lifts the suspension (v45 left it flagged). | Go: 6 checks (6 → 0); browser: 2 (2 → 0) |
| **P1-3 View-only**: fields editable, Save enabled, server says "expired" for a suspension | While read-only every input and every button that could save is switched off; reading, search, CSV export and printing stay on. The banner says "Business suspended" or "Subscription expired", whichever is true, and the server's refusal uses the same word. An expired business can still send a payment request and sign out (on Vercel this was blocked by a path check; it works now). | Go: 3 checks (3 → 0); browser: 3 (3 → 0) |
| **P1-4 Duplicate purchase invoice** | The server refuses a second purchase with the same supplier and invoice number (409, names the invoice and its date); a unique index in `db/020_v46.sql` stops it even if two requests race. The purchase form warns while you type a number that is already saved and keeps Save off. | Go: 8 checks (8 → 0); browser: 2 (2 → 0) |
| **P2-5 Licence note / trial dialog reason unclear** | Every licence dialog first says what it will change (suspend, extend, unsuspend, change plan, add note) and then asks for "Reason (written in the licence log)". The Subscription page now has a card "What this means today": trial days left and what happens on the end date, what to do when expired, and that a suspension needs the platform owner. | Go: 2 checks (2 → 0); browser: 3 (3 → 0) |
| **P2-6 Sidebar lower items off-screen; attendance table wasted space; POS message "0 left"; blank transition** | The sidebar scrolls inside itself on a laptop (last item reachable). Attendance tables are compact: one line per person, days across, the name column stays put while the days scroll, coloured marks (P L H A V). The POS line now says "N left after this sale", "the last N in stock: nothing left after this sale" or "out of stock: record the opening stock in Settings or a purchase first". The blank moment between screens is gone for every screen shown before (see P1-1). | Browser: sidebar 2 (2 → 0), attendance 3 (3 → 0), POS 2 (2 → 0) |
| **P2-7 Login 8/10: forms together, chart labels, sidebar overlap, toast** | One form at a time is asserted (it holds on v45 as well). Chart labels are 12 px type at every width (they were about 7 px on a phone). The sidebar header is rebuilt so the name, bell, Theme and Sign out never overlap; the brand name shows from 400 px up, the icon alone below that, and on a 320 px phone the icon sits in the menu drawer so the business picker keeps 128 px. The toast appears under the top bar on a phone, clear of the sticky Save button. The Back arrow no longer shows on the first screen. Bell and menu are drawn as icons, not text glyphs. | Browser: 4 checks (4 → 0) |
| **P2-8 Tenant 403, restore, staff PIN proof BLOCKED** | These could not be reached from the phone, so they are now written as counted checks against the real handlers: all six platform actions refused to a tenant (403), PIN stored as a bcrypt hash, five wrong PINs lock the profile, PIN reset needs a reason, old PIN dead after a reset, backup file carries no PIN hash, restore only into an empty business, old PIN dead after a restore. | Go harness v46: 59 checks, all pass (the behaviour already held on v45; now it is on record) |

## 2. Verification, with counts

Every fix was first written as a check that **fails on v45**, then fixed, then the same check passes on v46.

| Suite | On v45 (unchanged) | On v46 |
|---|---|---|
| Go `tests/v46.go` (new harness, Vercel-style routes) | 39 pass, **20 fail** | **59 pass, 0 fail** |
| Go `tests/audit.go` (security and isolation) | 67 pass | **67 pass, 0 fail** |
| Go `tests/e2e.go` (end-to-end) | 47 pass | **47 pass, 0 fail** |
| Go `go test ./...`, `go vet`, `gofmt` | — | pass, clean |
| Browser suite, Chromium, 320 / 390 px and 1280×720 | 19 pass, **37 fail** | **56 pass, 0 fail**, no page errors |
| Business read (`/api/state?unit=`), year of books, median of 30 calls | 8.3–9.9 ms | 4.7–5.7 ms |
| Same answer, both versions, same seed data | — | identical except the random staff code and timestamps |

Evidence logs are in the screenshots zip under `evidence/`. The browser suite and the local
PostgreSQL toolchain are not part of the source zip (the Go harnesses are).

## 3. What is not verified here (your phone is the gate)

- **Live speed on Vercel + Neon.** The timings above are from a local database. What you should feel on the phone: a save waits once instead of three times, and screens you have opened before appear at once.
- **Home-screen icon.** Android keeps the old icon until you remove the app from the home screen and add it again (browser menu → Add to Home screen). iOS may need the same.
- **Suspend / unsuspend with the real platform owner account**, and the mail links (verify, reset) — the mail provider is not configured in this sandbox.
- **World oil prices** need `EIA_API_KEY` in Vercel (unchanged from v45).

## 4. Upgrade

1. Back up. Run `db/020_v46.sql` (after 019). It adds six indexes and a unique invoice index. If two old purchases share one invoice number for the same supplier, the file stops and lists them: keep the right one, remove the mistaken one by hand (its stock and supplier bill too), run the file again. Safe to repeat.
2. Deploy the whole project, including `public/` (icons, `app.js`, `premium.css`, `manifest.webmanifest`, `sw.js`). Footer must show **v46**.
3. Remove the old home-screen icon and add the app again.

Two behaviour changes to know: an expired business can now send a payment request from the Subscription page (it was blocked on Vercel before), and Extend on a suspended business lifts the suspension.

## 5. Your phone test, in this order

1. Open the site: splash and sign-in show the icon and **Pump-Nigran**; footer says v46.
2. Sign in as owner. Open Dashboard, Accounts, Operations, Settings, Purchases, Reports once. Go back to each: every one opens at once, with no blank screen.
3. Settings → Cash variance limit → Save: one short wait, toast at the top, value kept.
4. Purchases → supplier Pak Oil (or any) → invoice number of a purchase already in the history: Save stays off and the reason shows. Change the number: Save comes back.
5. Lube → POS → a product with no stock: the line says "out of stock" and what to do.
6. Operations: attendance tables are short; days scroll sideways with the name staying in place.
7. Laptop (or landscape): the sidebar scrolls to its last item; the brand, bell and buttons do not overlap.
8. As platform owner, suspend your test business: on the business's phone the banner "Business suspended: view only" appears within 30 seconds without a reload; every Save is off; search, CSV and Print still work. Unsuspend: the banner goes and saving works again.
9. Licence Manager → Add note / Suspend: the dialog explains itself before asking for the reason.
10. Remove the old home-screen icon, add the app again: the new icon appears.

## 6. Files

- `pump-nigran-v46.zip` — the whole project (Go, `public/`, `db/020_v46.sql`, tests, this report, `BUG-LEDGER.md`).
- `pump-nigran-v46-screenshots.zip` — v46 screens at 320, 390 and 1280 px, the suspended state, light theme, and `evidence/` with every test log (v45 failing-first and v46 passing).
