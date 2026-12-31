-- Run once after 005. Existing owners stay verified.
BEGIN;
ALTER TABLE owners ADD COLUMN verified boolean NOT NULL DEFAULT true;
CREATE TABLE email_tokens(token_hash text PRIMARY KEY, owner_id int NOT NULL REFERENCES owners, kind text NOT NULL CHECK(kind IN('verify','reset')), created_at timestamptz NOT NULL DEFAULT now());
COMMIT;
