-- description: The tables of webhooks and their deliveries
-- migrate: up
-- Outgoing webhooks and their deliveries.

CREATE TABLE webhooks (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    owner uuid NOT NULL REFERENCES people(id) ON DELETE CASCADE,
    name text NOT NULL,
    url text NOT NULL,
    sealed_secret bytea NOT NULL,
    events text[] NOT NULL,
    texts boolean DEFAULT false NOT NULL,
    enabled boolean DEFAULT true NOT NULL,
    all_projects boolean DEFAULT false NOT NULL,
    stopped text DEFAULT '' NOT NULL,
    failing_since timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CHECK ((events <@ ARRAY['item.created', 'item.changed', 'comment.created']) AND (cardinality(events) > 0)),
    CHECK ((char_length(name) >= 1) AND (char_length(name) <= 40)),
    CHECK (stopped IN ('', 'gone', 'failing')),
    CHECK (char_length(url) <= 500)
);

CREATE TABLE webhook_deliveries (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    webhook_id uuid NOT NULL REFERENCES webhooks(id) ON DELETE CASCADE,
    activity_id bigint REFERENCES item_activity(id) ON DELETE CASCADE,
    event text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    due_at timestamp with time zone DEFAULT now(),
    attempts integer DEFAULT 0 NOT NULL,
    status integer DEFAULT 0 NOT NULL,
    problem text DEFAULT '' NOT NULL,
    sent_at timestamp with time zone
);
CREATE INDEX webhook_deliveries_activity ON webhook_deliveries (activity_id);
CREATE INDEX webhook_deliveries_due ON webhook_deliveries (due_at) WHERE (due_at IS NOT NULL);
CREATE INDEX webhook_deliveries_latest ON webhook_deliveries (webhook_id, created_at DESC);

CREATE TABLE webhook_projects (
    webhook_id uuid NOT NULL REFERENCES webhooks(id) ON DELETE CASCADE,
    project_id uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    PRIMARY KEY (webhook_id, project_id)
);

-- migrate: down
DROP TABLE IF EXISTS webhook_projects CASCADE;
DROP TABLE IF EXISTS webhook_deliveries CASCADE;
DROP TABLE IF EXISTS webhooks CASCADE;
