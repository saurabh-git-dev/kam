-- description: The job that posts to discussions keeps how it went under its new name
-- migrate: up
DELETE FROM background_work WHERE name='posts to discussions';
UPDATE background_work SET name='posts to discussions' WHERE name='posts to conversations';

-- migrate: down
DELETE FROM background_work WHERE name='posts to conversations';
UPDATE background_work SET name='posts to conversations' WHERE name='posts to discussions';
