-- description: The name an admin chose for the Slack app
-- needs: core/0036_notifications_reaction_notes
-- migrate: up
CREATE TABLE slack_app_names (
    one boolean DEFAULT true PRIMARY KEY,
    name text NOT NULL,
    CHECK (one)
);
-- migrate: down
DROP TABLE slack_app_names;
