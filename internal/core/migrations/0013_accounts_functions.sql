-- description: The functions and triggers of people, roles, sign-in and the settings of this kam
-- migrate: up
CREATE FUNCTION can(actor uuid, wanted text) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM members m JOIN role_permissions r ON r.kind=m.role_kind AND r.role=m.role
  WHERE m.person_id=actor AND r.permission IN ('*',wanted))
$$;

CREATE FUNCTION keep_known_time_zone() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 IF NEW.time_zone<>'' AND NOT known_time_zone(NEW.time_zone) THEN
  NEW.time_zone := '';
 END IF;
 RETURN NEW;
END $$;

CREATE FUNCTION keys_changed() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 PERFORM pg_notify('key_changes','');
 RETURN NULL;
END $$;

CREATE FUNCTION known_time_zone(zone text) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$ SELECT EXISTS(SELECT 1 FROM pg_timezone_names WHERE name=zone) $$;

CREATE FUNCTION member_role_kind() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 NEW.role_kind := CASE WHEN (SELECT kind FROM people WHERE id=NEW.person_id)='machine' THEN 'machine' ELSE 'instance' END;
 RETURN NEW;
END $$;

CREATE FUNCTION must_link(provider uuid, person uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$SELECT EXISTS(SELECT 1 FROM sign_in_providers o JOIN members m ON m.person_id=person
 WHERE o.id=provider AND o.enabled AND m.role<>'root' AND m.role=ANY(o.required_roles))$$;

CREATE FUNCTION time_zone(person uuid) RETURNS text
    LANGUAGE sql STABLE
    AS $$
 SELECT coalesce((SELECT nullif(p.time_zone,'') FROM people p WHERE p.id=person),current_setting('TimeZone'))
$$;

CREATE FUNCTION time_zones() RETURNS SETOF text
    LANGUAGE sql STABLE
    AS $$
 SELECT name FROM pg_timezone_names WHERE name ~ '^(Africa|America|Antarctica|Asia|Atlantic|Australia|Europe|Indian|Pacific)/' ORDER BY name
$$;

CREATE FUNCTION today(person uuid) RETURNS date
    LANGUAGE sql STABLE
    AS $$
 SELECT (now() AT TIME ZONE coalesce((SELECT nullif(p.time_zone,'') FROM people p WHERE p.id=person),'UTC'))::date
$$;

CREATE TRIGGER keep_known_time_zone BEFORE INSERT OR UPDATE OF time_zone ON people FOR EACH ROW EXECUTE FUNCTION keep_known_time_zone();

CREATE TRIGGER keys_changed AFTER INSERT OR DELETE OR UPDATE OF secret_hash, expires_at, person_id ON account_keys FOR EACH STATEMENT EXECUTE FUNCTION keys_changed();

CREATE TRIGGER keys_changed AFTER INSERT OR DELETE OR UPDATE ON members FOR EACH STATEMENT EXECUTE FUNCTION keys_changed();

CREATE TRIGGER keys_changed AFTER UPDATE OF active, deleted_at, name ON people FOR EACH STATEMENT EXECUTE FUNCTION keys_changed();

CREATE TRIGGER keys_changed AFTER INSERT OR DELETE OR UPDATE ON role_permissions FOR EACH STATEMENT EXECUTE FUNCTION keys_changed();

CREATE TRIGGER member_role_kind BEFORE INSERT OR UPDATE ON members FOR EACH ROW EXECUTE FUNCTION member_role_kind();

-- migrate: down
DROP TRIGGER keep_known_time_zone ON people;
DROP TRIGGER keys_changed ON account_keys;
DROP TRIGGER keys_changed ON members;
DROP TRIGGER keys_changed ON people;
DROP TRIGGER keys_changed ON role_permissions;
DROP TRIGGER member_role_kind ON members;
DROP FUNCTION can(uuid, text),
 keep_known_time_zone(),
 keys_changed(),
 known_time_zone(text),
 member_role_kind(),
 must_link(uuid, uuid),
 time_zone(uuid),
 time_zones(),
 today(uuid);
