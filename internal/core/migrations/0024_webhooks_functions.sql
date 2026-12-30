-- description: The functions and triggers of webhooks and their deliveries
-- migrate: up
CREATE FUNCTION webhook_reads(hook webhooks, project uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM people p WHERE p.id=hook.owner_id AND p.active) AND project_can(project,hook.owner_id,'project.read',false)
  AND EXISTS(SELECT 1 FROM projects p WHERE p.id=project)
  AND (hook.all_projects OR EXISTS(SELECT 1 FROM webhook_projects w WHERE w.webhook_id=hook.id AND w.project_id=project))
$$;

-- migrate: down
DROP FUNCTION webhook_reads(public.webhooks, uuid);
