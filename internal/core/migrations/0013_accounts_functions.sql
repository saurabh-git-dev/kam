-- description: The functions and triggers of people, roles, sign-in and the settings of this kam
-- migrate: up
CREATE OR REPLACE FUNCTION can(actor uuid, wanted text) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM members m JOIN role_permissions r ON r.kind='instance' AND r.role=m.role
  WHERE m.person_id=actor AND r.permission IN ('*',wanted))
$$;

CREATE OR REPLACE FUNCTION keep_known_time_zone() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 IF NEW.time_zone<>'' AND NOT known_time_zone(NEW.time_zone) THEN
  NEW.time_zone := '';
 END IF;
 RETURN NEW;
END $$;

CREATE OR REPLACE TRIGGER keep_known_time_zone BEFORE INSERT OR UPDATE OF time_zone ON people FOR EACH ROW EXECUTE FUNCTION keep_known_time_zone();

CREATE OR REPLACE FUNCTION known_time_zone(zone text) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$ SELECT EXISTS(SELECT 1 FROM pg_timezone_names WHERE name=zone) $$;

CREATE OR REPLACE FUNCTION must_link(provider uuid, person uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$SELECT EXISTS(SELECT 1 FROM sign_in_providers o JOIN members m ON m.person_id=person
 WHERE o.id=provider AND o.enabled AND m.role<>'root' AND m.role=ANY(o.required_roles))$$;

CREATE OR REPLACE FUNCTION time_zone(person uuid) RETURNS text
    LANGUAGE sql STABLE
    AS $$
 SELECT coalesce((SELECT nullif(p.time_zone,'') FROM people p WHERE p.id=person),current_setting('TimeZone'))
$$;

CREATE OR REPLACE FUNCTION time_zones() RETURNS SETOF text
    LANGUAGE sql STABLE
    AS $$
 SELECT name FROM pg_timezone_names WHERE name ~ '^(Africa|America|Antarctica|Asia|Atlantic|Australia|Europe|Indian|Pacific)/' ORDER BY name
$$;

CREATE OR REPLACE FUNCTION today(person uuid) RETURNS date
    LANGUAGE sql STABLE
    AS $$
 SELECT (now() AT TIME ZONE coalesce((SELECT nullif(p.time_zone,'') FROM people p WHERE p.id=person),'UTC'))::date
$$;

-- migrate: down
DROP TRIGGER IF EXISTS keep_known_time_zone ON people;
DROP FUNCTION IF EXISTS can;
DROP FUNCTION IF EXISTS keep_known_time_zone;
DROP FUNCTION IF EXISTS known_time_zone;
DROP FUNCTION IF EXISTS must_link;
DROP FUNCTION IF EXISTS time_zone;
DROP FUNCTION IF EXISTS time_zones;
DROP FUNCTION IF EXISTS today;
