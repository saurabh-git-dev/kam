-- description: One project_can(project, actor, wanted, even_archived) in place of project_can and project_allows. It reads the role of a person's or a machine account's own kind, so a machine account whose role holds a project permission now has it where project_allows asked for the instance role, as on importing and archiving.
-- migrate: up
CREATE FUNCTION project_can(project uuid, actor uuid, wanted text, even_archived boolean) RETURNS boolean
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

CREATE OR REPLACE FUNCTION file_usable(person uuid, file uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM files f WHERE f.id=file AND f.uploaded_by=person AND NOT file_linked(f.id))
  OR EXISTS(SELECT 1 FROM item_attachments a JOIN work_items w ON w.id=a.item_id
   WHERE a.id=file AND a.deleted_at IS NULL AND (NOT a.draft OR a.uploaded_by=person) AND project_can(w.project_id,person,'project.read',false))
  OR EXISTS(SELECT 1 FROM wiki_files x WHERE x.id=file AND (x.page_id IS NULL AND x.uploaded_by=person
   OR can(person,'wiki.read') AND EXISTS(SELECT 1 FROM wiki_pages w WHERE w.id=x.page_id AND w.deleted_at IS NULL AND (w.private_to IS NULL OR w.private_to=person))))
  OR EXISTS(SELECT 1 FROM pilot_session_files x JOIN pilot_sessions c ON c.id=x.session_id WHERE x.id=file AND c.person_id=person)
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

CREATE OR REPLACE FUNCTION webhook_reads(hook webhooks, project uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM people p WHERE p.id=hook.owner_id AND p.active) AND project_can(project,hook.owner_id,'project.read',false)
  AND EXISTS(SELECT 1 FROM projects p WHERE p.id=project)
  AND (hook.all_projects OR EXISTS(SELECT 1 FROM webhook_projects w WHERE w.webhook_id=hook.id AND w.project_id=project))
$$;

DROP FUNCTION project_can(uuid,uuid,text);
DROP FUNCTION project_allows(uuid,uuid,text);
-- migrate: down
CREATE OR REPLACE FUNCTION project_can(project uuid, actor uuid, wanted text) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM projects p JOIN members m ON m.person_id=actor
  WHERE p.id=project AND (p.archived_at IS NULL OR wanted='project.read') AND (
   EXISTS(SELECT 1 FROM role_permissions r WHERE r.kind=m.role_kind AND r.role=m.role AND r.permission IN ('*',wanted))
   OR EXISTS(SELECT 1 FROM project_members pm JOIN role_permissions r ON r.kind='project' AND r.role=pm.role AND r.permission=wanted
    WHERE pm.project_id=p.id AND pm.person_id=actor)))
 OR EXISTS(SELECT 1 FROM bots b JOIN project_members pm ON pm.person_id=b.person_id AND pm.project_id=project
  JOIN projects p ON p.id=pm.project_id AND (p.archived_at IS NULL OR wanted='project.read')
  JOIN role_permissions r ON r.kind='project' AND r.role=pm.role AND r.permission=wanted
  WHERE b.person_id=actor AND b.enabled AND b.retired_at IS NULL)
$$;

CREATE OR REPLACE FUNCTION project_allows(project uuid, actor uuid, wanted text) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM projects p JOIN members m ON m.person_id=actor
  WHERE p.id=project AND (
   EXISTS(SELECT 1 FROM role_permissions r WHERE r.kind='instance' AND r.role=m.role AND r.permission IN ('*',wanted))
   OR EXISTS(SELECT 1 FROM project_members pm JOIN role_permissions r ON r.kind='project' AND r.role=pm.role AND r.permission=wanted
    WHERE pm.project_id=p.id AND pm.person_id=actor)))
 OR EXISTS(SELECT 1 FROM bots b JOIN project_members pm ON pm.person_id=b.person_id AND pm.project_id=project
  JOIN role_permissions r ON r.kind='project' AND r.role=pm.role AND r.permission=wanted
  WHERE b.person_id=actor AND b.enabled AND b.retired_at IS NULL)
$$;

CREATE OR REPLACE FUNCTION file_usable(person uuid, file uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM files f WHERE f.id=file AND f.uploaded_by=person AND NOT file_linked(f.id))
  OR EXISTS(SELECT 1 FROM item_attachments a JOIN work_items w ON w.id=a.item_id
   WHERE a.id=file AND a.deleted_at IS NULL AND (NOT a.draft OR a.uploaded_by=person) AND project_can(w.project_id,person,'project.read'))
  OR EXISTS(SELECT 1 FROM wiki_files x WHERE x.id=file AND (x.page_id IS NULL AND x.uploaded_by=person
   OR can(person,'wiki.read') AND EXISTS(SELECT 1 FROM wiki_pages w WHERE w.id=x.page_id AND w.deleted_at IS NULL AND (w.private_to IS NULL OR w.private_to=person))))
  OR EXISTS(SELECT 1 FROM pilot_session_files x JOIN pilot_sessions c ON c.id=x.session_id WHERE x.id=file AND c.person_id=person)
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
   AND project_can(p.id,u.id,'project.read')) END
$$;

CREATE OR REPLACE FUNCTION webhook_reads(hook webhooks, project uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM people p WHERE p.id=hook.owner_id AND p.active) AND project_can(project,hook.owner_id,'project.read')
  AND EXISTS(SELECT 1 FROM projects p WHERE p.id=project)
  AND (hook.all_projects OR EXISTS(SELECT 1 FROM webhook_projects w WHERE w.webhook_id=hook.id AND w.project_id=project))
$$;

DROP FUNCTION project_can(uuid,uuid,text,boolean);
