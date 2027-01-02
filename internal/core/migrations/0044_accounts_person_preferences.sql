-- description: Each person's own preferences, one document per person
-- migrate: up
CREATE TABLE person_preferences (
    person_id uuid NOT NULL,
    preferences jsonb DEFAULT '{}'::jsonb NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT person_preferences_pkey PRIMARY KEY (person_id),
    CONSTRAINT person_preferences_person_id_fkey FOREIGN KEY (person_id) REFERENCES person_roles(person_id) ON DELETE CASCADE
);

-- migrate: down
DROP TABLE person_preferences;
