-- description: The permissions of a machine role count like those of an instance role
-- migrate: up
CREATE OR REPLACE FUNCTION can(actor uuid, wanted text) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM members m JOIN role_permissions r ON r.kind=m.role_kind AND r.role=m.role
  WHERE m.person_id=actor AND r.permission IN ('*',wanted))
$$;

CREATE OR REPLACE FUNCTION project_can(project uuid, actor uuid, wanted text) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM projects p JOIN members m ON m.person_id=actor
  WHERE p.id=project AND (p.archived_at IS NULL OR wanted='project.read') AND (
   EXISTS(SELECT 1 FROM role_permissions r WHERE r.kind=m.role_kind AND r.role=m.role AND r.permission IN ('*',wanted))
   OR EXISTS(SELECT 1 FROM project_members pm JOIN role_permissions r ON r.kind='project' AND r.role=pm.role AND r.permission=wanted
    WHERE pm.project_id=p.id AND pm.person_id=actor)))
$$;
-- migrate: down
CREATE OR REPLACE FUNCTION can(actor uuid, wanted text) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM members m JOIN role_permissions r ON r.kind='instance' AND r.role=m.role
  WHERE m.person_id=actor AND r.permission IN ('*',wanted))
$$;

CREATE OR REPLACE FUNCTION project_can(project uuid, actor uuid, wanted text) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM projects p JOIN members m ON m.person_id=actor
  WHERE p.id=project AND (p.archived_at IS NULL OR wanted='project.read') AND (
   EXISTS(SELECT 1 FROM role_permissions r WHERE r.kind='instance' AND r.role=m.role AND r.permission IN ('*',wanted))
   OR EXISTS(SELECT 1 FROM project_members pm JOIN role_permissions r ON r.kind='project' AND r.role=pm.role AND r.permission=wanted
    WHERE pm.project_id=p.id AND pm.person_id=actor)))
$$;
