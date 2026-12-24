-- description: Drop the retired states: no code writes them, and history names a state that is gone as deleted
-- migrate: up
DROP TABLE retired_triage_states, retired_workflow_states;

-- migrate: down
CREATE TABLE retired_triage_states (
    id uuid NOT NULL,
    project_id uuid,
    name text NOT NULL,
    "position" integer NOT NULL,
    aliases text[],
    CONSTRAINT retired_triage_states_pkey PRIMARY KEY (id),
    CONSTRAINT retired_triage_states_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
);

CREATE TABLE retired_workflow_states (
    id uuid NOT NULL,
    project_id uuid,
    name text,
    state_group text,
    "position" integer,
    aliases text[],
    is_duplicate boolean,
    icon text,
    color text,
    CONSTRAINT retired_workflow_states_pkey PRIMARY KEY (id),
    CONSTRAINT retired_workflow_states_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
);
