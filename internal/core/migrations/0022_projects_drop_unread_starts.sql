-- description: Drop unread_starts, which nothing reads or writes
-- migrate: up
DROP TABLE unread_starts;

-- migrate: down
CREATE TABLE unread_starts (
    at timestamp with time zone DEFAULT now() NOT NULL
);
INSERT INTO unread_starts (at) VALUES (now());
