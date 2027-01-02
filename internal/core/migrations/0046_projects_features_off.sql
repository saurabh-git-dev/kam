-- description: The features that one project turns off
-- migrate: up
ALTER TABLE projects ADD features_off text[] DEFAULT '{}'::text[] NOT NULL;

-- migrate: down
ALTER TABLE projects DROP features_off;
