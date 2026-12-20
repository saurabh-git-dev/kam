-- description: Bots, each of a kind that code describes, and the built-in Bot role of projects
-- migrate: up
-- A bot's name, whether it can be mentioned and where its rights come from are in code. Here is only which bots
-- there are, the connection of those that have one for each, and whether an admin has them on.
CREATE TABLE bots (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    key text NOT NULL,
    connection text,
    person_id uuid NOT NULL,
    enabled boolean DEFAULT true NOT NULL,
    retired_at timestamp with time zone,
    CONSTRAINT bots_pkey PRIMARY KEY (id),
    CONSTRAINT bots_person_id_key UNIQUE (person_id),
    CONSTRAINT bots_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id)
);
CREATE UNIQUE INDEX bots_current ON bots (key, coalesce(connection,'')) WHERE (retired_at IS NULL);

INSERT INTO bots(key,connection,person_id,enabled,retired_at)
SELECT b.kind,b.host,b.person_id,host_on(b.host),b.retired_at FROM code_host_bots b;
INSERT INTO bots(id,key,person_id) VALUES ('00000000-0000-4000-8000-000000000001','pilot','00000000-0000-4000-8000-000000000001');

INSERT INTO roles (kind, id, name, about, fixed, "position") VALUES ('project', 'bot', 'Bot', 'Reads, comments and changes items, for a bot', true, 3);
INSERT INTO role_permissions (kind, role, permission) VALUES ('project', 'bot', 'project.read'), ('project', 'bot', 'comments.write'), ('project', 'bot', 'items.write');

-- A host's bot now acts with its own role, so it joins the projects where it already completes items.
INSERT INTO project_members(project_id,person_id,role)
SELECT DISTINCT w.project_id,b.person_id,'bot' FROM item_merge_rules r JOIN work_items w ON w.id=r.item_id
 JOIN item_code_links l ON l.item_id=r.item_id AND NOT l.dismissed JOIN code_host_objects o ON o.id=l.object_id
 JOIN bots b ON b.connection=o.host AND b.retired_at IS NULL
ON CONFLICT DO NOTHING;

-- migrate: down
DELETE FROM project_members WHERE role='bot';
DELETE FROM role_permissions WHERE kind='project' AND role='bot';
DELETE FROM roles WHERE kind='project' AND id='bot';
DROP TABLE bots;
