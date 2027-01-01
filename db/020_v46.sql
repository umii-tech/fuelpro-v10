-- Run once after 019, before deploying v46. Safe to repeat (except the duplicate check below).
BEGIN;
-- 1. Every screen of a business reads the same few tables; these indexes keep each read
--    to the rows of that business as the books grow.
CREATE INDEX IF NOT EXISTS money_unit_account ON money(unit_id, sub_id);
CREATE INDEX IF NOT EXISTS expenses_unit_time ON expenses(unit_id, created_at DESC);
CREATE INDEX IF NOT EXISTS movements_unit_time ON movements(unit_id, created_at DESC);
CREATE INDEX IF NOT EXISTS pending_unit_status ON pending(unit_id, status);
CREATE INDEX IF NOT EXISTS audit_unit_id ON audit(unit_id, id DESC);
CREATE INDEX IF NOT EXISTS purchases_unit_time ON purchases(unit_id, created_at DESC);
-- 2. One invoice number is saved once per supplier and business. If older data already holds
--    the same invoice twice, this block stops with the list: keep the right row and delete the
--    mistaken one (its stock and supplier bill must be corrected by hand), then run this file again.
DO $$
DECLARE d text;
BEGIN
  SELECT string_agg(unit_id||'/'||supplier_id||' '||invoice||' x'||n, ', ') INTO d
    FROM (SELECT unit_id, supplier_id, btrim(invoice) invoice, count(*) n FROM purchases WHERE btrim(invoice)<>'' GROUP BY 1,2,3 HAVING count(*)>1) x;
  IF d IS NOT NULL THEN RAISE EXCEPTION 'Duplicate invoice numbers found (business/supplier invoice xcount): %. Nothing was changed.', d; END IF;
END $$;
CREATE UNIQUE INDEX IF NOT EXISTS purchases_invoice_once ON purchases(unit_id, supplier_id, lower(btrim(invoice))) WHERE btrim(invoice)<>'';
COMMIT;
