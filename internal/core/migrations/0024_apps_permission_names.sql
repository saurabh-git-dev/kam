-- description: What OAuth apps may do is named with the permissions of roles
-- migrate: up
-- One list of permissions (ATL-297): the rights of apps, grants and codes take the names of role permissions. Someone's
-- own inbox needs no right any more, so inbox.read and inbox.write go.
UPDATE oauth_apps SET rights=ARRAY(SELECT DISTINCT CASE r WHEN 'items.read' THEN 'project.read' WHEN 'items.create' THEN 'items.write' WHEN 'items.change' THEN 'items.write' WHEN 'projects.manage' THEN 'project.manage' ELSE r END FROM unnest(rights) r WHERE r NOT IN ('inbox.read','inbox.write') ORDER BY 1)::text[];
UPDATE oauth_grants SET rights=ARRAY(SELECT DISTINCT CASE r WHEN 'items.read' THEN 'project.read' WHEN 'items.create' THEN 'items.write' WHEN 'items.change' THEN 'items.write' WHEN 'projects.manage' THEN 'project.manage' ELSE r END FROM unnest(rights) r WHERE r NOT IN ('inbox.read','inbox.write') ORDER BY 1)::text[];
UPDATE oauth_codes SET rights=ARRAY(SELECT DISTINCT CASE r WHEN 'items.read' THEN 'project.read' WHEN 'items.create' THEN 'items.write' WHEN 'items.change' THEN 'items.write' WHEN 'projects.manage' THEN 'project.manage' ELSE r END FROM unnest(rights) r WHERE r NOT IN ('inbox.read','inbox.write') ORDER BY 1)::text[];

-- migrate: down
-- The inbox rights can't come back: an app has less afterwards, never more.
UPDATE oauth_apps SET rights=ARRAY(SELECT DISTINCT m FROM unnest(rights) r CROSS JOIN LATERAL unnest(CASE r WHEN 'project.read' THEN ARRAY['items.read']
 WHEN 'items.write' THEN ARRAY['items.create','items.change'] WHEN 'project.manage' THEN ARRAY['projects.manage'] ELSE ARRAY[r] END) m ORDER BY 1)::text[];
UPDATE oauth_grants SET rights=ARRAY(SELECT DISTINCT m FROM unnest(rights) r CROSS JOIN LATERAL unnest(CASE r WHEN 'project.read' THEN ARRAY['items.read']
 WHEN 'items.write' THEN ARRAY['items.create','items.change'] WHEN 'project.manage' THEN ARRAY['projects.manage'] ELSE ARRAY[r] END) m ORDER BY 1)::text[];
UPDATE oauth_codes SET rights=ARRAY(SELECT DISTINCT m FROM unnest(rights) r CROSS JOIN LATERAL unnest(CASE r WHEN 'project.read' THEN ARRAY['items.read']
 WHEN 'items.write' THEN ARRAY['items.create','items.change'] WHEN 'project.manage' THEN ARRAY['projects.manage'] ELSE ARRAY[r] END) m ORDER BY 1)::text[];
