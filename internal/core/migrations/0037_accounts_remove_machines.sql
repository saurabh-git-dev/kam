-- description: Machine accounts lose their OAuth apps and are deleted, so they can be made again with a key
-- migrate: up
-- The person rows stay, deleted, because the history of what they did names them.
WITH a AS (DELETE FROM oauth_apps WHERE kind='machine' RETURNING machine_id),
 p AS (UPDATE people SET active=false,deleted_at=coalesce(people.deleted_at,now()) FROM a WHERE people.id=a.machine_id),
 j AS (DELETE FROM project_members USING a WHERE person_id=a.machine_id)
DELETE FROM members USING a WHERE person_id=a.machine_id;
-- migrate: down
-- The apps and their secrets are gone: the accounts stay deleted.
SELECT 1;
