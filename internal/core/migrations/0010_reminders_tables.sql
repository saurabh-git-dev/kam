-- description: The tables of personal reminders and their runs
-- migrate: up
-- Reminders: a person's own notes and Pilot prompts on a schedule, and each time one ran.

CREATE TABLE reminders (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    person_id uuid NOT NULL,
    kind text NOT NULL,
    title text NOT NULL,
    body text DEFAULT ''::text NOT NULL,
    projects uuid[] DEFAULT '{}'::uuid[] NOT NULL,
    schedule jsonb NOT NULL,
    time_zone text DEFAULT ''::text NOT NULL,
    ends_on date,
    channels text[] DEFAULT '{}'::text[] NOT NULL,
    paused boolean DEFAULT false NOT NULL,
    failures integer DEFAULT 0 NOT NULL,
    next_at timestamp with time zone,
    session_id uuid,
    created_via text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    places jsonb DEFAULT '{}'::jsonb NOT NULL,
    item_id uuid,
    CONSTRAINT reminders_body_check CHECK ((length(body) <= 8000)),
    CONSTRAINT reminders_pkey PRIMARY KEY (id),
    CONSTRAINT reminders_places_check CHECK ((jsonb_typeof(places) = 'object'::text)),
    CONSTRAINT reminders_schedule_check CHECK (((jsonb_typeof(schedule) = 'object'::text) AND ((schedule ->> 'kind'::text) = ANY (ARRAY['once'::text, 'day'::text, 'week'::text, 'month'::text])))),
    CONSTRAINT reminders_title_check CHECK ((length(title) <= 120)),
    CONSTRAINT reminders_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE SET NULL,
    CONSTRAINT reminders_person_id_fkey FOREIGN KEY (person_id) REFERENCES person_roles(person_id) ON DELETE CASCADE,
    CONSTRAINT reminders_session_id_fkey FOREIGN KEY (session_id) REFERENCES pilot_sessions(id) ON DELETE SET NULL
);
CREATE INDEX reminders_due ON reminders (next_at) WHERE (next_at IS NOT NULL);
CREATE INDEX reminders_item ON reminders (item_id) WHERE (item_id IS NOT NULL);
CREATE INDEX reminders_owner ON reminders (person_id, created_at);

CREATE TABLE reminder_runs (
    id bigint GENERATED ALWAYS AS IDENTITY NOT NULL,
    reminder_id uuid NOT NULL,
    person_id uuid NOT NULL,
    due_at timestamp with time zone NOT NULL,
    status text DEFAULT 'running'::text NOT NULL,
    reason text DEFAULT ''::text NOT NULL,
    body text DEFAULT ''::text NOT NULL,
    message_id bigint,
    request_id bigint,
    read_at timestamp with time zone,
    deliver_at timestamp with time zone,
    pending text[] DEFAULT '{}'::text[] NOT NULL,
    attempts integer DEFAULT 0 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    retry_at timestamp with time zone,
    CONSTRAINT reminder_runs_once UNIQUE (reminder_id, due_at),
    CONSTRAINT reminder_runs_pkey PRIMARY KEY (id),
    CONSTRAINT reminder_runs_message_id_fkey FOREIGN KEY (message_id) REFERENCES pilot_messages(id) ON DELETE SET NULL,
    CONSTRAINT reminder_runs_person_id_fkey FOREIGN KEY (person_id) REFERENCES person_roles(person_id) ON DELETE CASCADE,
    CONSTRAINT reminder_runs_reminder_id_fkey FOREIGN KEY (reminder_id) REFERENCES reminders(id) ON DELETE CASCADE,
    CONSTRAINT reminder_runs_request_id_fkey FOREIGN KEY (request_id) REFERENCES pilot_requests(id) ON DELETE SET NULL
);
CREATE INDEX reminder_runs_inbox ON reminder_runs (person_id, created_at DESC);
CREATE INDEX reminder_runs_pending ON reminder_runs (retry_at) WHERE (pending <> '{}'::text[]);

-- migrate: down
DROP TABLE reminder_runs,
 reminders;
