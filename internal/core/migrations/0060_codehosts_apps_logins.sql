-- description: The code host apps kam is installed as are code_host_apps, and people's logins there code_host_logins
-- migrate: up
ALTER TABLE code_host_sites RENAME TO code_host_apps;
ALTER TABLE code_host_apps RENAME CONSTRAINT code_host_sites_pkey TO code_host_apps_pkey;
ALTER TABLE code_host_apps RENAME CONSTRAINT code_host_sites_installation_id_check TO code_host_apps_installation_id_check;
ALTER TABLE code_host_people RENAME TO code_host_logins;
ALTER TABLE code_host_logins RENAME CONSTRAINT code_host_people_pkey TO code_host_logins_pkey;
ALTER TABLE code_host_logins RENAME CONSTRAINT code_host_people_person_id_fkey TO code_host_logins_person_id_fkey;
ALTER TABLE code_host_logins RENAME CONSTRAINT code_host_people_site_fkey TO code_host_logins_site_fkey;

UPDATE schema_history SET down=regexp_replace(regexp_replace(down,
 '\mcode_host_sites\M','code_host_apps','g'),'\mcode_host_people\M','code_host_logins','g');
UPDATE schema_detached SET on_table='code_host_apps' WHERE on_table='code_host_sites';
UPDATE schema_detached SET on_table='code_host_logins' WHERE on_table='code_host_people';
UPDATE schema_detached SET definition=regexp_replace(regexp_replace(definition,
 '\mcode_host_sites\M','code_host_apps','g'),'\mcode_host_people\M','code_host_logins','g');
-- migrate: down
UPDATE schema_history SET down=regexp_replace(regexp_replace(down,
 '\mcode_host_apps\M','code_host_sites','g'),'\mcode_host_logins\M','code_host_people','g');
UPDATE schema_detached SET on_table='code_host_sites' WHERE on_table='code_host_apps';
UPDATE schema_detached SET on_table='code_host_people' WHERE on_table='code_host_logins';
UPDATE schema_detached SET definition=regexp_replace(regexp_replace(definition,
 '\mcode_host_apps\M','code_host_sites','g'),'\mcode_host_logins\M','code_host_people','g');

ALTER TABLE code_host_logins RENAME CONSTRAINT code_host_logins_site_fkey TO code_host_people_site_fkey;
ALTER TABLE code_host_logins RENAME CONSTRAINT code_host_logins_person_id_fkey TO code_host_people_person_id_fkey;
ALTER TABLE code_host_logins RENAME CONSTRAINT code_host_logins_pkey TO code_host_people_pkey;
ALTER TABLE code_host_logins RENAME TO code_host_people;
ALTER TABLE code_host_apps RENAME CONSTRAINT code_host_apps_installation_id_check TO code_host_sites_installation_id_check;
ALTER TABLE code_host_apps RENAME CONSTRAINT code_host_apps_pkey TO code_host_sites_pkey;
ALTER TABLE code_host_apps RENAME TO code_host_sites;
