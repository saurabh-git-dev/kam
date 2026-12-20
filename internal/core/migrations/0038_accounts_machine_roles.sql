-- description: A machine account has a hidden role of its own, of kind machine
-- migrate: up
ALTER TABLE roles DROP CONSTRAINT roles_kind_check;
ALTER TABLE roles ADD CONSTRAINT roles_kind_check CHECK (kind IN ('instance', 'project', 'machine'));

-- A machine account takes a role of kind machine, everyone else one of kind instance.
ALTER TABLE members ALTER COLUMN role_kind DROP EXPRESSION;

CREATE OR REPLACE FUNCTION member_role_kind() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 NEW.role_kind := CASE WHEN (SELECT kind FROM people WHERE id=NEW.person_id)='machine' THEN 'machine' ELSE 'instance' END;
 RETURN NEW;
END $$;

CREATE OR REPLACE TRIGGER member_role_kind BEFORE INSERT OR UPDATE ON members FOR EACH ROW EXECUTE FUNCTION member_role_kind();

-- A machine role belongs to one account only.
CREATE UNIQUE INDEX members_machine_role ON members (role) WHERE role_kind = 'machine';
-- migrate: down
DELETE FROM members WHERE role_kind = 'machine';
DELETE FROM roles WHERE kind = 'machine';
DROP INDEX IF EXISTS members_machine_role;
DROP TRIGGER IF EXISTS member_role_kind ON members;
DROP FUNCTION IF EXISTS member_role_kind;
ALTER TABLE members DROP CONSTRAINT members_role;
ALTER TABLE members DROP COLUMN role_kind;
ALTER TABLE members ADD COLUMN role_kind text GENERATED ALWAYS AS ('instance') STORED NOT NULL;
ALTER TABLE members ADD CONSTRAINT members_role FOREIGN KEY (role_kind, role) REFERENCES roles(kind, id);
ALTER TABLE roles DROP CONSTRAINT roles_kind_check;
ALTER TABLE roles ADD CONSTRAINT roles_kind_check CHECK (kind IN ('instance', 'project'));
