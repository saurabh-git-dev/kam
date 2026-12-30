-- description: The functions and triggers of Pilot's chats, settings, suggestions and other services
-- migrate: up
CREATE FUNCTION connection_can(connection uuid, actor uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM pilot_connections c JOIN person_roles m ON m.person_id=actor
  WHERE c.id=connection AND (can(actor,'*')
   OR EXISTS(SELECT 1 FROM pilot_connection_access a WHERE a.connection_id=c.id AND (a.role=m.role OR a.person_id=actor))))
$$;

CREATE FUNCTION connection_tool_can(connection uuid, tool text, actor uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM pilot_connections c JOIN person_roles m ON m.person_id=actor
  WHERE c.id=connection AND c.enabled AND connection_can(c.id,actor)
   AND EXISTS(SELECT 1 FROM jsonb_array_elements(c.tools) t WHERE t->>'name'=connection_tool_can.tool AND (t->>'on')::boolean)
   AND (can(actor,'*')
    OR NOT EXISTS(SELECT 1 FROM pilot_connection_tool_access a WHERE a.connection_id=c.id AND a.tool=connection_tool_can.tool)
    OR EXISTS(SELECT 1 FROM pilot_connection_tool_access a WHERE a.connection_id=c.id AND a.tool=connection_tool_can.tool AND a.role=m.role)))
$$;

CREATE FUNCTION count_suggestion() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 INSERT INTO pilot_counts(topic,name) VALUES ('suggestion',CASE WHEN TG_OP='INSERT' THEN 'made' ELSE NEW.status END)
 ON CONFLICT(day,topic,name) DO UPDATE SET count=pilot_counts.count+1;
 RETURN NULL;
END $$;

CREATE FUNCTION pilot() RETURNS uuid
    LANGUAGE sql IMMUTABLE
    AS $$ SELECT '00000000-0000-4000-8000-000000000001'::uuid $$;

CREATE FUNCTION pilot_on(project uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM projects p JOIN pilot_settings a ON a.enabled AND EXISTS(SELECT 1 FROM ai_accounts v WHERE v.enabled)
  LEFT JOIN pilot_project_settings s ON s.project_id=p.id WHERE p.id=project AND coalesce(s.mode,'propose')<>'off')
$$;

CREATE TRIGGER count_decision AFTER UPDATE OF status ON pilot_actions FOR EACH ROW WHEN ((old.status IS DISTINCT FROM new.status)) EXECUTE FUNCTION count_suggestion();
CREATE TRIGGER count_suggestion AFTER INSERT ON pilot_actions FOR EACH ROW EXECUTE FUNCTION count_suggestion();

-- migrate: down
DROP TRIGGER count_decision ON pilot_actions;
DROP TRIGGER count_suggestion ON pilot_actions;
DROP FUNCTION pilot_on(uuid);
DROP FUNCTION pilot();
DROP FUNCTION count_suggestion();
DROP FUNCTION connection_tool_can(uuid, text, uuid);
DROP FUNCTION connection_can(uuid, uuid);
