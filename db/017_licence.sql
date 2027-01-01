-- Run once after 016, before deploying v43. Additive; last login is recorded from now on.
BEGIN;
ALTER TABLE owners ADD COLUMN IF NOT EXISTS last_login timestamptz;
CREATE TABLE IF NOT EXISTS licence_log(id bigserial PRIMARY KEY, org_id int NOT NULL REFERENCES orgs, actor text NOT NULL, detail text NOT NULL, created_at timestamptz NOT NULL DEFAULT now());
CREATE OR REPLACE FUNCTION note_login() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN UPDATE owners SET last_login=now() WHERE id=NEW.owner_id; RETURN NEW; END $$;
DROP TRIGGER IF EXISTS owner_login ON owner_sessions;
CREATE TRIGGER owner_login AFTER INSERT ON owner_sessions FOR EACH ROW EXECUTE FUNCTION note_login();
COMMIT;
