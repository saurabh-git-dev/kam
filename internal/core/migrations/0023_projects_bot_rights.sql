-- description: A bot that is on has the rights of its role in each project that added it
-- migrate: up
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

-- migrate: down
CREATE OR REPLACE FUNCTION project_allows(project uuid, actor uuid, wanted text) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM projects p JOIN members m ON m.person_id=actor
  WHERE p.id=project AND (
   EXISTS(SELECT 1 FROM role_permissions r WHERE r.kind='instance' AND r.role=m.role AND r.permission IN ('*',wanted))
   OR EXISTS(SELECT 1 FROM project_members pm JOIN role_permissions r ON r.kind='project' AND r.role=pm.role AND r.permission=wanted
    WHERE pm.project_id=p.id AND pm.person_id=actor)))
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
