-- description: The functions and triggers of Pilot's chats, settings, suggestions and other services
-- migrate: up
CREATE OR REPLACE FUNCTION ai_on(project uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM projects p JOIN ai_settings a ON a.enabled AND EXISTS(SELECT 1 FROM ai_providers v WHERE v.enabled)
  LEFT JOIN ai_project_settings s ON s.project_id=p.id WHERE p.id=project AND coalesce(s.mode,'propose')<>'off')
$$;

CREATE OR REPLACE FUNCTION connection_can(connection uuid, actor uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM pilot_connections c JOIN members m ON m.person_id=actor
  WHERE c.id=connection AND (can(actor,'*')
   OR EXISTS(SELECT 1 FROM pilot_connection_access a WHERE a.connection_id=c.id AND (a.role=m.role OR a.person_id=actor))))
$$;

-- Whether Pilot may call one tool of another service for this person now: the service is on and theirs to use, the
-- tool is allowed, and it is for their role. Checked again just before each call, so a change takes effect at once.
CREATE OR REPLACE FUNCTION connection_tool_can(connection uuid, tool text, actor uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM pilot_connections c JOIN members m ON m.person_id=actor
  WHERE c.id=connection AND c.enabled AND connection_can(c.id,actor)
   AND EXISTS(SELECT 1 FROM jsonb_array_elements(c.tools) t WHERE t->>'name'=connection_tool_can.tool AND (t->>'on')::boolean)
   AND (can(actor,'*')
    OR NOT EXISTS(SELECT 1 FROM pilot_connection_tool_access a WHERE a.connection_id=c.id AND a.tool=connection_tool_can.tool)
    OR EXISTS(SELECT 1 FROM pilot_connection_tool_access a WHERE a.connection_id=c.id AND a.tool=connection_tool_can.tool AND a.role=m.role)))
$$;

CREATE OR REPLACE FUNCTION count_suggestion() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 INSERT INTO pilot_counts(topic,name) VALUES ('suggestion',CASE WHEN TG_OP='INSERT' THEN 'made' ELSE NEW.status END)
 ON CONFLICT(day,topic,name) DO UPDATE SET count=pilot_counts.count+1;
 RETURN NULL;
END $$;

CREATE OR REPLACE TRIGGER count_decision AFTER UPDATE OF status ON ai_suggestions FOR EACH ROW WHEN ((old.status IS DISTINCT FROM new.status)) EXECUTE FUNCTION count_suggestion();
CREATE OR REPLACE TRIGGER count_suggestion AFTER INSERT ON ai_suggestions FOR EACH ROW EXECUTE FUNCTION count_suggestion();

CREATE OR REPLACE FUNCTION pilot() RETURNS uuid
    LANGUAGE sql IMMUTABLE
    AS $$ SELECT '00000000-0000-4000-8000-000000000001'::uuid $$;

-- migrate: down
DROP TRIGGER IF EXISTS count_decision ON ai_suggestions;
DROP TRIGGER IF EXISTS count_suggestion ON ai_suggestions;
DROP FUNCTION IF EXISTS ai_on;
DROP FUNCTION IF EXISTS connection_can;
DROP FUNCTION IF EXISTS connection_tool_can;
DROP FUNCTION IF EXISTS count_suggestion;
DROP FUNCTION IF EXISTS pilot;
