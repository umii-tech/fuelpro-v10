-- Run once after 020, before deploying. Safe to repeat. A tank without a chart keeps working in litres.
BEGIN;
CREATE TABLE IF NOT EXISTS dip_charts(unit_id int NOT NULL, item_id int NOT NULL, mm int NOT NULL CHECK(mm>=0), qty bigint NOT NULL CHECK(qty>=0), PRIMARY KEY(item_id,mm), FOREIGN KEY(unit_id,item_id) REFERENCES items(unit_id,id));
ALTER TABLE dips ADD COLUMN IF NOT EXISTS mm int, ADD COLUMN IF NOT EXISTS note text NOT NULL DEFAULT '';
COMMIT;
