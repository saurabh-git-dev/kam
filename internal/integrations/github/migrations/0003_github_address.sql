-- description: GitHub's address, github.com or a GitHub Enterprise server, kept with its App and given to core's site
-- needs: core/0036_notifications_reaction_notes
-- migrate: up
ALTER TABLE github_app_registration_states ADD COLUMN address text NOT NULL DEFAULT 'https://github.com';
ALTER TABLE github_registered_apps ADD COLUMN address text NOT NULL DEFAULT 'https://github.com';

CREATE OR REPLACE FUNCTION github_keep_site() RETURNS trigger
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

CREATE OR REPLACE TRIGGER github_keep_site AFTER INSERT OR DELETE OR UPDATE OF active_installation_id, address ON github_registered_apps FOR EACH ROW EXECUTE FUNCTION github_keep_site();

-- migrate: down
CREATE OR REPLACE FUNCTION github_keep_site() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 IF TG_OP='DELETE' THEN
  DELETE FROM code_host_sites WHERE kind='github';
 ELSE
  INSERT INTO code_host_sites(kind,name,installation_id) VALUES ('github','GitHub',NEW.active_installation_id)
  ON CONFLICT (kind) DO UPDATE SET installation_id=EXCLUDED.installation_id;
 END IF;
 RETURN NULL;
END $$;

CREATE OR REPLACE TRIGGER github_keep_site AFTER INSERT OR DELETE OR UPDATE OF active_installation_id ON github_registered_apps FOR EACH ROW EXECUTE FUNCTION github_keep_site();
ALTER TABLE github_registered_apps DROP COLUMN address;
ALTER TABLE github_app_registration_states DROP COLUMN address;
