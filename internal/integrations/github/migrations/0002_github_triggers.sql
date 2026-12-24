-- description: GitHub's triggers: the site and logins core reads, and forgetting a deleted person
-- needs: core/0021_webhooks_functions
-- migrate: up
CREATE FUNCTION github_forget_person() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 DELETE FROM github_accounts WHERE person_id=NEW.id;
 DELETE FROM github_account_states WHERE person_id=NEW.id;
 DELETE FROM github_app_registration_states WHERE actor=NEW.id;
 RETURN NULL;
END $$;

CREATE FUNCTION github_keep_login() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 IF TG_OP<>'INSERT' THEN
  DELETE FROM code_host_people WHERE site='github' AND person_id=OLD.person_id;
 END IF;
 IF TG_OP<>'DELETE' THEN
  INSERT INTO code_host_people(site,person_id,login) VALUES ('github',NEW.person_id,NEW.login)
  ON CONFLICT (site,person_id) DO UPDATE SET login=EXCLUDED.login;
 END IF;
 RETURN NULL;
END $$;

CREATE FUNCTION github_keep_site() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 IF TG_OP='DELETE' THEN
  DELETE FROM code_host_sites WHERE kind='github';
 ELSE
  INSERT INTO code_host_sites(kind,name,installation_id,address) VALUES ('github','GitHub',NEW.active_installation_id,NEW.address)
  ON CONFLICT (kind) DO UPDATE SET installation_id=EXCLUDED.installation_id,address=EXCLUDED.address;
 END IF;
 RETURN NULL;
END $$;

CREATE TRIGGER github_forget_person AFTER UPDATE OF deleted_at ON people FOR EACH ROW WHEN (((old.deleted_at IS NULL) AND (new.deleted_at IS NOT NULL))) EXECUTE FUNCTION github_forget_person();

CREATE TRIGGER github_keep_login AFTER INSERT OR DELETE OR UPDATE OF login, person_id ON github_accounts FOR EACH ROW EXECUTE FUNCTION github_keep_login();

CREATE TRIGGER github_keep_site AFTER INSERT OR DELETE OR UPDATE OF active_installation_id, address ON github_registered_apps FOR EACH ROW EXECUTE FUNCTION github_keep_site();

-- migrate: down
DROP TRIGGER github_forget_person ON people;
DROP TRIGGER github_keep_login ON github_accounts;
DROP TRIGGER github_keep_site ON github_registered_apps;
DROP FUNCTION github_forget_person(),
 github_keep_login(),
 github_keep_site();
