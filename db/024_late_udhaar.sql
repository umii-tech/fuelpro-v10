BEGIN;
CREATE TABLE IF NOT EXISTS late_udhaar(
 id bigserial PRIMARY KEY, unit_id int NOT NULL REFERENCES units, client_id text NOT NULL CHECK(length(client_id)>=8),
 shift_id text NOT NULL, customer_id int NOT NULL, amount bigint NOT NULL CHECK(amount>0), reason text NOT NULL CHECK(length(reason)>=3),
 status text NOT NULL DEFAULT 'pending' CHECK(status IN('pending','approved','rejected')),
 created_by text NOT NULL, created_at timestamptz NOT NULL DEFAULT now(), decided_by text, decided_at timestamptz,
 UNIQUE(unit_id,client_id), FOREIGN KEY(unit_id,customer_id) REFERENCES parties(unit_id,id));
COMMIT;
