-- description: Which models Pilot uses for each kind of task, in the order it tries them
-- migrate: up
-- A task is chat, summary or general. For chat the one row is the model a new chat starts with; for the others the rows
-- in rank order are the model and the ones tried after it.
CREATE TABLE pilot_task_models (
    task text NOT NULL,
    model_id uuid NOT NULL,
    effort text DEFAULT ''::text NOT NULL,
    rank integer NOT NULL,
    CONSTRAINT pilot_task_models_pkey PRIMARY KEY (task, model_id),
    CONSTRAINT pilot_task_models_rank_key UNIQUE (task, rank),
    CONSTRAINT pilot_task_models_effort_check CHECK ((length(effort) <= 20)),
    CONSTRAINT pilot_task_models_model_id_fkey FOREIGN KEY (model_id) REFERENCES ai_models(id) ON DELETE CASCADE
);
-- migrate: down
DROP TABLE pilot_task_models;
