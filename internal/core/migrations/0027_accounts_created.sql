-- description: When each account was made
-- migrate: up
-- Unknown for an account made before this, unless the history says when someone added it.
ALTER TABLE people ADD COLUMN created_at timestamp with time zone;
ALTER TABLE people ALTER COLUMN created_at SET DEFAULT now();
UPDATE people p SET created_at=h.at
FROM (SELECT detail,max(at) AS at FROM instance_history WHERE action='Added a person' GROUP BY detail) h
WHERE h.detail=p.email AND NOT p.machine;

-- migrate: down
ALTER TABLE people DROP COLUMN created_at;
