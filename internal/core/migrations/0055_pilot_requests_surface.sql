-- description: A request keeps the surface it was asked on, by that name
-- migrate: up
ALTER TABLE pilot_requests RENAME COLUMN category TO surface;
-- migrate: down
ALTER TABLE pilot_requests RENAME COLUMN surface TO category;
