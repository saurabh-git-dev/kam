-- description: A person's role in kam is in person_roles
-- migrate: up
ALTER TABLE members RENAME TO person_roles;
ALTER TABLE person_roles RENAME CONSTRAINT members_pkey TO person_roles_pkey;
ALTER TABLE person_roles RENAME CONSTRAINT members_person_id_fkey TO person_roles_person_id_fkey;
ALTER TABLE person_roles RENAME CONSTRAINT members_provider_id_fkey TO person_roles_provider_id_fkey;
ALTER TABLE person_roles RENAME CONSTRAINT members_role TO person_roles_role;
ALTER INDEX members_machine_role RENAME TO person_roles_machine_role;

CREATE OR REPLACE FUNCTION can(actor uuid, wanted text) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM person_roles m JOIN role_permissions r ON r.kind=m.role_kind AND r.role=m.role
  WHERE m.person_id=actor AND r.permission IN ('*',wanted))
$$;

CREATE OR REPLACE FUNCTION connection_can(connection uuid, actor uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM pilot_connections c JOIN person_roles m ON m.person_id=actor
  WHERE c.id=connection AND (can(actor,'*')
   OR EXISTS(SELECT 1 FROM pilot_connection_access a WHERE a.connection_id=c.id AND (a.role=m.role OR a.person_id=actor))))
$$;

CREATE OR REPLACE FUNCTION connection_tool_can(connection uuid, tool text, actor uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM pilot_connections c JOIN person_roles m ON m.person_id=actor
  WHERE c.id=connection AND c.enabled AND connection_can(c.id,actor)
   AND EXISTS(SELECT 1 FROM jsonb_array_elements(c.tools) t WHERE t->>'name'=connection_tool_can.tool AND (t->>'on')::boolean)
   AND (can(actor,'*')
    OR NOT EXISTS(SELECT 1 FROM pilot_connection_tool_access a WHERE a.connection_id=c.id AND a.tool=connection_tool_can.tool)
    OR EXISTS(SELECT 1 FROM pilot_connection_tool_access a WHERE a.connection_id=c.id AND a.tool=connection_tool_can.tool AND a.role=m.role)))
$$;

CREATE OR REPLACE FUNCTION must_link(provider uuid, person uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$SELECT EXISTS(SELECT 1 FROM sign_in_providers o JOIN person_roles m ON m.person_id=person
 WHERE o.id=provider AND o.enabled AND m.role<>'root' AND m.role=ANY(o.required_roles))$$;

CREATE OR REPLACE FUNCTION project_can(project uuid, actor uuid, wanted text, even_archived boolean) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM projects p JOIN person_roles m ON m.person_id=actor
  WHERE p.id=project AND (even_archived OR p.archived_at IS NULL OR wanted='project.read') AND (
   EXISTS(SELECT 1 FROM role_permissions r WHERE r.kind=m.role_kind AND r.role=m.role AND r.permission IN ('*',wanted))
   OR EXISTS(SELECT 1 FROM project_members pm JOIN role_permissions r ON r.kind='project' AND r.role=pm.role AND r.permission=wanted
    WHERE pm.project_id=p.id AND pm.person_id=actor)))
 OR EXISTS(SELECT 1 FROM bots b JOIN project_members pm ON pm.person_id=b.person_id AND pm.project_id=project
  JOIN projects p ON p.id=pm.project_id AND (even_archived OR p.archived_at IS NULL OR wanted='project.read')
  JOIN role_permissions r ON r.kind='project' AND r.role=pm.role AND r.permission=wanted
  WHERE b.person_id=actor AND b.enabled AND b.retired_at IS NULL)
$$;

CREATE OR REPLACE FUNCTION text_mentions(item uuid, actor uuid, body text, before text, kept uuid[]) RETURNS uuid[]
    LANGUAGE sql STABLE
    AS $$
 SELECT CASE WHEN strpos(body,'](person:')=0 THEN '{}'::uuid[] ELSE ARRAY(
  SELECT u.id FROM work_items w JOIN projects p ON p.id=w.project_id
  CROSS JOIN person_roles m JOIN people u ON u.id=m.person_id AND u.active
  WHERE w.id=item AND u.id=ANY(mentioned(body)) AND u.id<>actor
   AND (u.id<>ALL(mentioned(before)) OR u.id=ANY(kept))
   AND (NOT u.machine OR u.kind='bot' AND NOT EXISTS(SELECT 1 FROM people a WHERE a.id=actor AND a.machine))
   AND project_can(p.id,u.id,'project.read',false)) END
$$;

UPDATE schema_history SET down=regexp_replace(down,'\mmembers\M(?!\.)','person_roles','g');
UPDATE schema_detached SET on_table='person_roles' WHERE on_table='members';
UPDATE schema_detached SET definition=regexp_replace(definition,'\mmembers\M(?!\.)','person_roles','g');
-- migrate: down
UPDATE schema_history SET down=regexp_replace(down,'\mperson_roles\M','members','g');
UPDATE schema_detached SET on_table='members' WHERE on_table='person_roles';
UPDATE schema_detached SET definition=regexp_replace(definition,'\mperson_roles\M','members','g');

CREATE OR REPLACE FUNCTION can(actor uuid, wanted text) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM members m JOIN role_permissions r ON r.kind=m.role_kind AND r.role=m.role
  WHERE m.person_id=actor AND r.permission IN ('*',wanted))
$$;

CREATE OR REPLACE FUNCTION connection_can(connection uuid, actor uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM pilot_connections c JOIN members m ON m.person_id=actor
  WHERE c.id=connection AND (can(actor,'*')
   OR EXISTS(SELECT 1 FROM pilot_connection_access a WHERE a.connection_id=c.id AND (a.role=m.role OR a.person_id=actor))))
$$;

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

CREATE OR REPLACE FUNCTION must_link(provider uuid, person uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$SELECT EXISTS(SELECT 1 FROM sign_in_providers o JOIN members m ON m.person_id=person
 WHERE o.id=provider AND o.enabled AND m.role<>'root' AND m.role=ANY(o.required_roles))$$;

CREATE OR REPLACE FUNCTION project_can(project uuid, actor uuid, wanted text, even_archived boolean) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM projects p JOIN members m ON m.person_id=actor
  WHERE p.id=project AND (even_archived OR p.archived_at IS NULL OR wanted='project.read') AND (
   EXISTS(SELECT 1 FROM role_permissions r WHERE r.kind=m.role_kind AND r.role=m.role AND r.permission IN ('*',wanted))
   OR EXISTS(SELECT 1 FROM project_members pm JOIN role_permissions r ON r.kind='project' AND r.role=pm.role AND r.permission=wanted
    WHERE pm.project_id=p.id AND pm.person_id=actor)))
 OR EXISTS(SELECT 1 FROM bots b JOIN project_members pm ON pm.person_id=b.person_id AND pm.project_id=project
  JOIN projects p ON p.id=pm.project_id AND (even_archived OR p.archived_at IS NULL OR wanted='project.read')
  JOIN role_permissions r ON r.kind='project' AND r.role=pm.role AND r.permission=wanted
  WHERE b.person_id=actor AND b.enabled AND b.retired_at IS NULL)
$$;

CREATE OR REPLACE FUNCTION text_mentions(item uuid, actor uuid, body text, before text, kept uuid[]) RETURNS uuid[]
    LANGUAGE sql STABLE
    AS $$
 SELECT CASE WHEN strpos(body,'](person:')=0 THEN '{}'::uuid[] ELSE ARRAY(
  SELECT u.id FROM work_items w JOIN projects p ON p.id=w.project_id
  CROSS JOIN members m JOIN people u ON u.id=m.person_id AND u.active
  WHERE w.id=item AND u.id=ANY(mentioned(body)) AND u.id<>actor
   AND (u.id<>ALL(mentioned(before)) OR u.id=ANY(kept))
   AND (NOT u.machine OR u.kind='bot' AND NOT EXISTS(SELECT 1 FROM people a WHERE a.id=actor AND a.machine))
   AND project_can(p.id,u.id,'project.read',false)) END
$$;

ALTER INDEX person_roles_machine_role RENAME TO members_machine_role;
ALTER TABLE person_roles RENAME CONSTRAINT person_roles_role TO members_role;
ALTER TABLE person_roles RENAME CONSTRAINT person_roles_provider_id_fkey TO members_provider_id_fkey;
ALTER TABLE person_roles RENAME CONSTRAINT person_roles_person_id_fkey TO members_person_id_fkey;
ALTER TABLE person_roles RENAME CONSTRAINT person_roles_pkey TO members_pkey;
ALTER TABLE person_roles RENAME TO members;
