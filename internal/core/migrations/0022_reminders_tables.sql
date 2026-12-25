-- description: The tables of personal reminders and their runs
-- migrate: up
-- Reminders: a person's own notes and Pilot prompts on a schedule, and each time one ran.

CREATE TABLE reminders (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    person_id uuid NOT NULL,
    -- note or pilot.
    kind text NOT NULL,
    title text NOT NULL,
    -- The note's Markdown, or Pilot's prompt.
    body text DEFAULT ''::text NOT NULL,
    -- Pilot's scope; empty is every project the owner may read.
    projects uuid[] DEFAULT '{}'::uuid[] NOT NULL,
    -- {kind, every, days, at, start}, checked by the app.
    schedule jsonb NOT NULL,
    -- Empty is the owner's zone at run time.
    time_zone text DEFAULT ''::text NOT NULL,
    ends_on date,
    -- Channels besides the inbox.
    channels text[] DEFAULT '{}'::text[] NOT NULL,
    paused boolean DEFAULT false NOT NULL,
    -- Skipped or failed runs in a row; three pause it.
    failures integer DEFAULT 0 NOT NULL,
    -- Empty when paused, ended or removed.
    next_at timestamp with time zone,
    -- The Pilot reminder's chat, made on its first run.
    chat_id uuid,
    -- Empty, pilot or app:<id>.
    created_via text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    -- Removed; it can be restored for 90 days.
    deleted_at timestamp with time zone,
    CONSTRAINT reminders_title_check CHECK ((length(title) <= 120)),
    CONSTRAINT reminders_body_check CHECK ((length(body) <= 8000)),
    CONSTRAINT reminders_schedule_check CHECK (((jsonb_typeof(schedule) = 'object'::text) AND ((schedule ->> 'kind'::text) = ANY (ARRAY['once'::text, 'day'::text, 'week'::text, 'month'::text])))),
    CONSTRAINT reminders_pkey PRIMARY KEY (id),
    CONSTRAINT reminders_chat_id_fkey FOREIGN KEY (chat_id) REFERENCES pilot_chats(id) ON DELETE SET NULL,
    CONSTRAINT reminders_person_id_fkey FOREIGN KEY (person_id) REFERENCES members(person_id) ON DELETE CASCADE
);
CREATE INDEX reminders_owner ON reminders (person_id, created_at);
CREATE INDEX reminders_due ON reminders (next_at) WHERE next_at IS NOT NULL;

-- One row for each time a reminder ran. It is the reminder's entry in the inbox, and pending lists the channels it
-- still goes to, at deliver_at, which a snooze moves later.
CREATE TABLE reminder_runs (
    id bigint GENERATED ALWAYS AS IDENTITY,
    reminder_id uuid NOT NULL,
    person_id uuid NOT NULL,
    -- The scheduled time this run is for.
    due_at timestamp with time zone NOT NULL,
    -- running, sent, skipped or failed.
    status text DEFAULT 'running'::text NOT NULL,
    -- Why it was skipped or failed, shown to the owner.
    reason text DEFAULT ''::text NOT NULL,
    -- The note's text, or the short summary for the notice.
    body text DEFAULT ''::text NOT NULL,
    -- Pilot's answer in the reminder's chat.
    message_id bigint,
    -- The billed Pilot request, for the cost.
    request_id bigint,
    read_at timestamp with time zone,
    deliver_at timestamp with time zone,
    pending text[] DEFAULT '{}'::text[] NOT NULL,
    attempts integer DEFAULT 0 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT reminder_runs_pkey PRIMARY KEY (id),
    CONSTRAINT reminder_runs_once UNIQUE (reminder_id, due_at),
    CONSTRAINT reminder_runs_message_id_fkey FOREIGN KEY (message_id) REFERENCES pilot_messages(id) ON DELETE SET NULL,
    CONSTRAINT reminder_runs_person_id_fkey FOREIGN KEY (person_id) REFERENCES members(person_id) ON DELETE CASCADE,
    CONSTRAINT reminder_runs_reminder_id_fkey FOREIGN KEY (reminder_id) REFERENCES reminders(id) ON DELETE CASCADE,
    CONSTRAINT reminder_runs_request_id_fkey FOREIGN KEY (request_id) REFERENCES pilot_requests(id) ON DELETE SET NULL
);
CREATE INDEX reminder_runs_inbox ON reminder_runs (person_id, created_at DESC);
CREATE INDEX reminder_runs_pending ON reminder_runs (deliver_at) WHERE pending <> '{}'::text[];

-- area: notifications
-- Whether a place gets a person's reminders that name no channels of their own. The inbox always does, whatever it says.
ALTER TABLE notification_places ADD COLUMN reminders boolean DEFAULT false NOT NULL;
UPDATE notification_places SET reminders = true WHERE person_id IS NULL AND provider IN ('inbox', 'email');

-- migrate: down
ALTER TABLE notification_places DROP COLUMN reminders;
DROP TABLE reminder_runs,
 reminders;
