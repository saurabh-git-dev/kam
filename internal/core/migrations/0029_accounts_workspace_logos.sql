-- description: The workspace's logo, kept as the icons the web app serves in place of the product's own
-- migrate: up
-- One row for each icon address, such as icon-192.png, made from the logo Root uploaded. No rows: the product's icons.
CREATE TABLE workspace_logos (
    name text PRIMARY KEY,
    image bytea NOT NULL,
    type text NOT NULL,
    uploaded_at timestamp with time zone DEFAULT now() NOT NULL
);
-- migrate: down
DROP TABLE workspace_logos;
