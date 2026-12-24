-- description: Pilot keeps what each person asked, and which calls to a provider each request made
-- migrate: up
-- One row for each thing a person asks Pilot. Feature is the place in kam that asked, such as chat or item_summary;
-- task is the setting that chose the models. A running request is being answered.
CREATE TABLE pilot_requests (
    id bigint GENERATED ALWAYS AS IDENTITY,
    person_id uuid NOT NULL,
    project_id uuid,
    chat_id uuid,
    feature text NOT NULL,
    task text NOT NULL,
    status text DEFAULT 'running'::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    ended_at timestamp with time zone,
    CONSTRAINT pilot_requests_pkey PRIMARY KEY (id),
    CONSTRAINT pilot_requests_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE,
    CONSTRAINT pilot_requests_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE SET NULL,
    CONSTRAINT pilot_requests_chat_id_fkey FOREIGN KEY (chat_id) REFERENCES pilot_chats(id) ON DELETE SET NULL
);
CREATE INDEX pilot_requests_period ON pilot_requests (created_at);
-- Whether someone is being answered right now.
CREATE INDEX pilot_requests_running ON pilot_requests (person_id) WHERE status = 'running';

-- A call belongs to the one request that made it.
CREATE TABLE pilot_request_calls (
    usage_id bigint NOT NULL,
    request_id bigint NOT NULL,
    CONSTRAINT pilot_request_calls_pkey PRIMARY KEY (usage_id),
    CONSTRAINT pilot_request_calls_usage_id_fkey FOREIGN KEY (usage_id) REFERENCES ai_usage(id) ON DELETE CASCADE,
    CONSTRAINT pilot_request_calls_request_id_fkey FOREIGN KEY (request_id) REFERENCES pilot_requests(id) ON DELETE CASCADE
);
CREATE INDEX pilot_request_calls_request ON pilot_request_calls (request_id);

-- A message of Pilot names the request that wrote it, for what its answer used.
ALTER TABLE pilot_messages ADD COLUMN request_id bigint;
ALTER TABLE pilot_messages ADD CONSTRAINT pilot_messages_request_id_fkey FOREIGN KEY (request_id) REFERENCES pilot_requests(id) ON DELETE SET NULL;
-- migrate: down
ALTER TABLE pilot_messages DROP COLUMN request_id;
DROP TABLE pilot_request_calls;
DROP TABLE pilot_requests;
