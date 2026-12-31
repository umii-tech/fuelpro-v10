-- Run once after 007.
BEGIN;
ALTER TABLE units ADD COLUMN discount_pct int NOT NULL DEFAULT 5 CHECK(discount_pct BETWEEN 0 AND 100);
CREATE TABLE sales(id text PRIMARY KEY, unit_id int NOT NULL REFERENCES units, actor text NOT NULL, customer_id int, account text NOT NULL, gross bigint NOT NULL DEFAULT 0, discount bigint NOT NULL, total bigint NOT NULL DEFAULT 0, refunded bigint NOT NULL DEFAULT 0, created_at timestamptz NOT NULL DEFAULT now(), FOREIGN KEY(unit_id,customer_id) REFERENCES parties(unit_id,id));
CREATE TABLE sale_lines(sale_id text NOT NULL REFERENCES sales, unit_id int NOT NULL, item_id int NOT NULL, qty bigint NOT NULL CHECK(qty>0), price bigint NOT NULL, returned bigint NOT NULL DEFAULT 0 CHECK(returned<=qty), PRIMARY KEY(sale_id,item_id), FOREIGN KEY(unit_id,item_id) REFERENCES items(unit_id,id));
ALTER TABLE payroll ADD COLUMN account text NOT NULL DEFAULT 'cash' CHECK(account IN('cash','bank','digital','safe'));
CREATE OR REPLACE FUNCTION salary_cash() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN INSERT INTO money(unit_id,account,amount,note) VALUES(NEW.unit_id,NEW.account,-NEW.amount,NEW.kind); RETURN NEW; END $$;
COMMIT;
