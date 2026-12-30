-- description: The tables of webhooks and their deliveries
-- migrate: up
-- Outgoing webhooks and their deliveries.

CREATE TABLE webhooks (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    owner_id uuid NOT NULL,
    name text NOT NULL,
    url text NOT NULL,
    sealed_secret bytea NOT NULL,
    events text[] NOT NULL,
    texts boolean DEFAULT false NOT NULL,
    enabled boolean DEFAULT true NOT NULL,
    all_projects boolean DEFAULT false NOT NULL,
    stopped text DEFAULT ''::text NOT NULL,
    failing_since timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT webhooks_events_check CHECK (((events <@ ARRAY['item.created'::text, 'item.changed'::text, 'comment.created'::text]) AND (cardinality(events) > 0))),
    CONSTRAINT webhooks_name_check CHECK (((char_length(name) >= 1) AND (char_length(name) <= 40))),
    CONSTRAINT webhooks_pkey PRIMARY KEY (id),
    CONSTRAINT webhooks_stopped_check CHECK ((stopped = ANY (ARRAY[''::text, 'gone'::text, 'failing'::text]))),
    CONSTRAINT webhooks_url_check CHECK ((char_length(url) <= 500)),
    CONSTRAINT webhooks_owner_id_fkey FOREIGN KEY (owner_id) REFERENCES people(id) ON DELETE CASCADE
);

CREATE TABLE webhook_deliveries (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    webhook_id uuid NOT NULL,
    activity_id bigint,
    event text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    due_at timestamp with time zone DEFAULT now(),
    attempts integer DEFAULT 0 NOT NULL,
    status integer DEFAULT 0 NOT NULL,
    problem text DEFAULT ''::text NOT NULL,
    sent_at timestamp with time zone,
    CONSTRAINT webhook_deliveries_pkey PRIMARY KEY (id),
    CONSTRAINT webhook_deliveries_activity_id_fkey FOREIGN KEY (activity_id) REFERENCES item_activities(id) ON DELETE CASCADE,
    CONSTRAINT webhook_deliveries_webhook_id_fkey FOREIGN KEY (webhook_id) REFERENCES webhooks(id) ON DELETE CASCADE
);
CREATE INDEX webhook_deliveries_activity ON webhook_deliveries (activity_id);
CREATE INDEX webhook_deliveries_due ON webhook_deliveries (due_at) WHERE (due_at IS NOT NULL);
CREATE INDEX webhook_deliveries_latest ON webhook_deliveries (webhook_id, created_at DESC);

CREATE TABLE webhook_projects (
    webhook_id uuid NOT NULL,
    project_id uuid NOT NULL,
    CONSTRAINT webhook_projects_pkey PRIMARY KEY (webhook_id, project_id),
    CONSTRAINT webhook_projects_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE,
    CONSTRAINT webhook_projects_webhook_id_fkey FOREIGN KEY (webhook_id) REFERENCES webhooks(id) ON DELETE CASCADE
);

-- migrate: down
DROP TABLE webhook_projects,
 webhook_deliveries,
 webhooks;
