-- description: The one API key of a machine account, and the notice that clears the copies kam keeps of keys
-- migrate: up
-- Only the hash of the secret is kept. The secret is 32 random bytes, so a plain SHA-256 is enough.
CREATE TABLE account_keys (
    id text PRIMARY KEY,
    person_id uuid NOT NULL UNIQUE REFERENCES people(id) ON DELETE CASCADE,
    secret_hash bytea NOT NULL,
    created_by text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    expires_at timestamp with time zone,
    last_used_at timestamp with time zone,
    CHECK (char_length(id) <= 40)
);

-- Every copy of kam forgets the keys it checked when a key, a machine account or its role changes.
CREATE OR REPLACE FUNCTION keys_changed() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 PERFORM pg_notify('key_changes','');
 RETURN NULL;
END $$;

CREATE OR REPLACE TRIGGER keys_changed AFTER INSERT OR DELETE OR UPDATE OF secret_hash, expires_at, person_id ON account_keys
 FOR EACH STATEMENT EXECUTE FUNCTION keys_changed();
CREATE OR REPLACE TRIGGER keys_changed AFTER INSERT OR DELETE OR UPDATE ON role_permissions
 FOR EACH STATEMENT EXECUTE FUNCTION keys_changed();
CREATE OR REPLACE TRIGGER keys_changed AFTER INSERT OR DELETE OR UPDATE ON members
 FOR EACH STATEMENT EXECUTE FUNCTION keys_changed();
CREATE OR REPLACE TRIGGER keys_changed AFTER UPDATE OF active, deleted_at, name ON people
 FOR EACH STATEMENT EXECUTE FUNCTION keys_changed();
-- migrate: down
DROP TRIGGER IF EXISTS keys_changed ON people;
DROP TRIGGER IF EXISTS keys_changed ON members;
DROP TRIGGER IF EXISTS keys_changed ON role_permissions;
DROP TRIGGER IF EXISTS keys_changed ON account_keys;
DROP FUNCTION IF EXISTS keys_changed;
DROP TABLE IF EXISTS account_keys;
