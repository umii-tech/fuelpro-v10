-- Run once after 004. Existing stations become organization 1.
BEGIN;
CREATE TABLE orgs(id serial PRIMARY KEY, name text NOT NULL, plan text NOT NULL DEFAULT 'trial', station_limit int NOT NULL DEFAULT 1, expires_at timestamptz NOT NULL DEFAULT now()+interval '14 days');
INSERT INTO orgs(name,plan,station_limit,expires_at) VALUES('Existing business','enterprise',100,'2099-01-01');
ALTER TABLE stations ADD COLUMN org_id int NOT NULL DEFAULT 1 REFERENCES orgs, DROP CONSTRAINT stations_name_key, ADD UNIQUE(org_id,name);
ALTER TABLE stations ALTER COLUMN org_id DROP DEFAULT;
CREATE TABLE owners(id serial PRIMARY KEY, org_id int NOT NULL REFERENCES orgs, email text NOT NULL UNIQUE, pass_hash text NOT NULL, fails int NOT NULL DEFAULT 0, locked_until timestamptz);
CREATE TABLE owner_sessions(token_hash text PRIMARY KEY, owner_id int NOT NULL REFERENCES owners, expires_at timestamptz NOT NULL);
CREATE TABLE payments(id serial PRIMARY KEY, org_id int NOT NULL REFERENCES orgs, plan text NOT NULL, txn_ref text NOT NULL UNIQUE, status text NOT NULL DEFAULT 'pending', created_at timestamptz NOT NULL DEFAULT now(), decided_at timestamptz, decided_by text);
ALTER TABLE money DROP CONSTRAINT money_account_check, ADD CHECK(account IN('cash','bank','digital','safe'));
ALTER TABLE pending ADD COLUMN decided_at timestamptz;
COMMIT;
