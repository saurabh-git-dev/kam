-- description: GitHub tells core who people are at its site and where the site is, no longer by triggers that write core's tables
-- needs: core/0056_pilot_actions_file_session
-- migrate: up
DROP TRIGGER github_keep_login ON github_accounts;
DROP TRIGGER github_keep_site ON github_registered_apps;
DROP FUNCTION github_keep_login(),
 github_keep_site();

-- migrate: down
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

CREATE TRIGGER github_keep_login AFTER INSERT OR DELETE OR UPDATE OF login, person_id ON github_accounts FOR EACH ROW EXECUTE FUNCTION github_keep_login();

CREATE TRIGGER github_keep_site AFTER INSERT OR DELETE OR UPDATE OF active_installation_id, address ON github_registered_apps FOR EACH ROW EXECUTE FUNCTION github_keep_site();
