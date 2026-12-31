-- Run once after 010. Additive; keeps all data.
BEGIN;
-- Low stock alert level, in the same unit as stock (0 = no alert).
ALTER TABLE items ADD COLUMN IF NOT EXISTS reorder bigint NOT NULL DEFAULT 0 CHECK(reorder>=0);
CREATE INDEX IF NOT EXISTS sales_unit_time ON sales(unit_id, created_at DESC);
COMMIT;
