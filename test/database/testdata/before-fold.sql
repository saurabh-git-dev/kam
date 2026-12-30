--
-- PostgreSQL database dump
--

\restrict EtoFLLeS5zn2yyWoxFFKzdU4kLXLN0GvifuLtmIvFiAU4elPlMWrZeK4UucWLja

-- Dumped from database version 16.16 (Debian 16.16-1.pgdg13+1)
-- Dumped by pg_dump version 16.16 (Debian 16.16-1.pgdg13+1)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Name: pg_trgm; Type: EXTENSION; Schema: -; Owner: -
--

CREATE EXTENSION IF NOT EXISTS pg_trgm WITH SCHEMA public;


--
-- Name: EXTENSION pg_trgm; Type: COMMENT; Schema: -; Owner: 
--

COMMENT ON EXTENSION pg_trgm IS 'text similarity measurement and index searching based on trigrams';


--
-- Name: announce_project(uuid); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.announce_project(project uuid) RETURNS void
    LANGUAGE sql
    AS $$
 SELECT pg_notify('project_changes',p.key) FROM projects p WHERE p.id=project
$$;


ALTER FUNCTION public.announce_project(project uuid) OWNER TO postgres;

--
-- Name: assignee_names(uuid); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.assignee_names(item uuid) RETURNS text
    LANGUAGE sql STABLE
    AS $$
 SELECT coalesce(string_agg(coalesce(nullif(u.name,''),u.email),', ' ORDER BY u.name,u.id),'')
 FROM item_assignees a JOIN people u ON u.id=a.person_id WHERE a.item_id=item
$$;


ALTER FUNCTION public.assignee_names(item uuid) OWNER TO postgres;

--
-- Name: blocker_changed(); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.blocker_changed() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 PERFORM note_blocked(r.target_id,NEW.actor_id) FROM (SELECT target_id FROM item_relations WHERE source_id=NEW.item_id AND kind='blocks' ORDER BY target_id) r;
 RETURN NULL;
END $$;


ALTER FUNCTION public.blocker_changed() OWNER TO postgres;

--
-- Name: can(uuid, text); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.can(actor uuid, wanted text) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM person_roles m JOIN role_permissions r ON r.kind=m.role_kind AND r.role=m.role
  WHERE m.person_id=actor AND r.permission IN ('*',wanted))
$$;


ALTER FUNCTION public.can(actor uuid, wanted text) OWNER TO postgres;

--
-- Name: change_text(text, text); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.change_text(field text, value text) RETURNS text
    LANGUAGE sql STABLE
    AS $$
 SELECT CASE WHEN coalesce(value,'')='' OR field IN ('comment','description') THEN ''
  WHEN field='state' THEN coalesce((SELECT s.name FROM project_states s WHERE s.id::text=value),'')
  WHEN field IN ('assignee','also assigned') THEN coalesce((SELECT p.name FROM people p WHERE p.id::text=value),'')
  WHEN field='cycle' THEN coalesce((SELECT c.name FROM cycles c WHERE c.id::text=value),'')
  WHEN field='module' THEN coalesce((SELECT m.name FROM modules m WHERE m.id::text=value),'')
  ELSE value END
$$;


ALTER FUNCTION public.change_text(field text, value text) OWNER TO postgres;

--
-- Name: check_relation_parent(); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.check_relation_parent() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 -- Serialize changes to parents before reading the proposed parent's chain.
 PERFORM pg_advisory_xact_lock(hashtextextended('item_parents', 1));
 IF EXISTS (
   WITH RECURSIVE ancestors(id) AS (
     SELECT NEW.target_id
     UNION
     SELECT r.target_id FROM ancestors a JOIN item_relations r ON r.source_id=a.id
     WHERE r.kind='parent'
   )
   SELECT 1 FROM ancestors WHERE id=NEW.source_id
 ) THEN
   RAISE EXCEPTION 'Circular work item hierarchy' USING ERRCODE='23514', CONSTRAINT='item_parent_acyclic';
 END IF;
 RETURN NEW;
END;
$$;


ALTER FUNCTION public.check_relation_parent() OWNER TO postgres;

--
-- Name: connection_can(uuid, uuid); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.connection_can(connection uuid, actor uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM pilot_connections c JOIN person_roles m ON m.person_id=actor
  WHERE c.id=connection AND (can(actor,'*')
   OR EXISTS(SELECT 1 FROM pilot_connection_access a WHERE a.connection_id=c.id AND (a.role=m.role OR a.person_id=actor))))
$$;


ALTER FUNCTION public.connection_can(connection uuid, actor uuid) OWNER TO postgres;

--
-- Name: connection_tool_can(uuid, text, uuid); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.connection_tool_can(connection uuid, tool text, actor uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM pilot_connections c JOIN person_roles m ON m.person_id=actor
  WHERE c.id=connection AND c.enabled AND connection_can(c.id,actor)
   AND EXISTS(SELECT 1 FROM jsonb_array_elements(c.tools) t WHERE t->>'name'=connection_tool_can.tool AND (t->>'on')::boolean)
   AND (can(actor,'*')
    OR NOT EXISTS(SELECT 1 FROM pilot_connection_tool_access a WHERE a.connection_id=c.id AND a.tool=connection_tool_can.tool)
    OR EXISTS(SELECT 1 FROM pilot_connection_tool_access a WHERE a.connection_id=c.id AND a.tool=connection_tool_can.tool AND a.role=m.role)))
$$;


ALTER FUNCTION public.connection_tool_can(connection uuid, tool text, actor uuid) OWNER TO postgres;

--
-- Name: count_suggestion(); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.count_suggestion() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 INSERT INTO pilot_counts(topic,name) VALUES ('suggestion',CASE WHEN TG_OP='INSERT' THEN 'made' ELSE NEW.status END)
 ON CONFLICT(day,topic,name) DO UPDATE SET count=pilot_counts.count+1;
 RETURN NULL;
END $$;


ALTER FUNCTION public.count_suggestion() OWNER TO postgres;

--
-- Name: default_state_aliases(text); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.default_state_aliases(state_group text) RETURNS text[]
    LANGUAGE sql IMMUTABLE
    AS $$
 SELECT CASE WHEN state_group='started' THEN ARRAY['in progress','open','inprogress','in-progress','progress']::text[]
 ELSE ARRAY[]::text[] END
$$;


ALTER FUNCTION public.default_state_aliases(state_group text) OWNER TO postgres;

--
-- Name: field_words(uuid, text, text[]); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.field_words(field uuid, kind text, value text[]) RETURNS text
    LANGUAGE sql STABLE
    AS $$
 SELECT CASE WHEN value IS NULL THEN ''
  WHEN kind IN ('choice','choices') THEN coalesce((SELECT string_agg(o.name,', ' ORDER BY o.position,o.name) FROM project_field_options o WHERE o.field_id=field AND o.id::text=ANY(value)),'')
  WHEN kind='person' THEN coalesce((SELECT p.name FROM people p WHERE p.id::text=value[1]),'')
  WHEN kind='checkbox' THEN 'Yes'
  ELSE value[1] END
$$;


ALTER FUNCTION public.field_words(field uuid, kind text, value text[]) OWNER TO postgres;

--
-- Name: file_linked(uuid); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.file_linked(file uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM item_attachments WHERE id=file) OR EXISTS(SELECT 1 FROM wiki_files WHERE id=file)
  OR EXISTS(SELECT 1 FROM pilot_session_files WHERE id=file) OR EXISTS(SELECT 1 FROM item_text_version_files WHERE file_id=file)
$$;


ALTER FUNCTION public.file_linked(file uuid) OWNER TO postgres;

--
-- Name: file_usable(uuid, uuid); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.file_usable(person uuid, file uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM files f WHERE f.id=file AND f.uploaded_by=person AND NOT file_linked(f.id))
  OR EXISTS(SELECT 1 FROM item_attachments a JOIN work_items w ON w.id=a.item_id
   WHERE a.id=file AND a.deleted_at IS NULL AND (NOT a.draft OR a.uploaded_by=person) AND project_can(w.project_id,person,'project.read',false))
  OR EXISTS(SELECT 1 FROM wiki_files x WHERE x.id=file AND (x.page_id IS NULL AND x.uploaded_by=person
   OR can(person,'wiki.read') AND EXISTS(SELECT 1 FROM wiki_pages w WHERE w.id=x.page_id AND w.deleted_at IS NULL AND (w.private_to IS NULL OR w.private_to=person))))
  OR EXISTS(SELECT 1 FROM pilot_session_files x JOIN pilot_sessions c ON c.id=x.session_id WHERE x.id=file AND c.person_id=person)
$$;


ALTER FUNCTION public.file_usable(person uuid, file uuid) OWNER TO postgres;

--
-- Name: find_mentions(); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.find_mentions() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 IF NEW.field IN ('comment','comment edited') THEN RETURN NEW; END IF;
 IF NEW.field<>'description' THEN
  NEW.mentions := '{}';
  RETURN NEW;
 END IF;
 NEW.mentions := text_mentions(NEW.item_id,NEW.actor_id,NEW.new_value,
  CASE WHEN TG_OP='UPDATE' THEN OLD.new_value ELSE coalesce(NEW.old_value,'') END,
  CASE WHEN TG_OP='UPDATE' THEN OLD.mentions ELSE '{}' END);
 RETURN NEW;
END
$$;


ALTER FUNCTION public.find_mentions() OWNER TO postgres;

--
-- Name: forget_code_host(); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.forget_code_host() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 DELETE FROM code_host_objects WHERE host=OLD.id::text;
 PERFORM retire_host_bot(OLD.id::text);
 RETURN NULL;
END;
$$;


ALTER FUNCTION public.forget_code_host() OWNER TO postgres;

--
-- Name: host_bot(text); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.host_bot(which text) RETURNS uuid
    LANGUAGE plpgsql
    AS $$
DECLARE named text; sort text; bot uuid;
BEGIN
 SELECT h.name,h.kind INTO named,sort FROM code_hosts h WHERE h.id::text=which;
 SELECT b.person_id INTO bot FROM bots b WHERE b.connection=which AND b.retired_at IS NULL;
 IF named IS NULL THEN
  RETURN bot;
 END IF;
 IF bot IS NULL THEN
  -- The bot of a host that comes back keeps its history: its address finds it.
  UPDATE people SET active=true,name=named WHERE email='host-'||which||'@bot.invalid' AND kind='bot' RETURNING id INTO bot;
  IF bot IS NULL THEN
   INSERT INTO people(id,email,name,machine,kind) VALUES (gen_random_uuid(),'host-'||which||'@bot.invalid',named,true,'bot')
   RETURNING id INTO bot;
  END IF;
  INSERT INTO bots(key,connection,person_id) VALUES (sort,which,bot);
 ELSE
  UPDATE people SET name=named WHERE id=bot AND name<>named;
 END IF;
 RETURN bot;
END $$;


ALTER FUNCTION public.host_bot(which text) OWNER TO postgres;

--
-- Name: is_blocked(uuid); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.is_blocked(item uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM item_relations r JOIN work_items b ON b.id=r.source_id JOIN project_states s ON s.id=b.state_id
  WHERE r.target_id=item AND r.kind='blocks' AND b.archived_at IS NULL AND s.state_group NOT IN ('completed','cancelled'))
$$;


ALTER FUNCTION public.is_blocked(item uuid) OWNER TO postgres;

--
-- Name: item_by_key(text, bigint); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.item_by_key(project_key text, item_number bigint) RETURNS uuid
    LANGUAGE sql STABLE
    AS $$
 SELECT coalesce(
  (SELECT w.id FROM work_items w JOIN projects p ON p.id=w.project_id WHERE p.key=project_key AND w.number=item_number),
  (SELECT f.item_id FROM item_former_keys f JOIN projects p ON p.id=f.project_id WHERE p.key=project_key AND f.number=item_number))
$$;


ALTER FUNCTION public.item_by_key(project_key text, item_number bigint) OWNER TO postgres;

--
-- Name: item_closed_at(); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.item_closed_at() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE
 closed boolean;
BEGIN
 SELECT s.state_group IN ('completed','cancelled') INTO closed FROM project_states s WHERE s.id=NEW.state_id;
 IF NOT coalesce(closed,false) THEN
  NEW.closed_at := NULL;
 ELSIF TG_OP='INSERT' THEN
  NEW.closed_at := coalesce(NEW.closed_at,NEW.completed_at,now());
 ELSIF NEW.state_id IS DISTINCT FROM OLD.state_id OR OLD.closed_at IS NULL THEN
  -- A completion time given with the change, as an import does, is when it closed.
  NEW.closed_at := CASE WHEN NEW.completed_at IS NOT NULL AND NEW.completed_at IS DISTINCT FROM OLD.completed_at
   THEN NEW.completed_at ELSE now() END;
 END IF;
 RETURN NEW;
END $$;


ALTER FUNCTION public.item_closed_at() OWNER TO postgres;

--
-- Name: item_followers(uuid); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.item_followers(item uuid) RETURNS TABLE(person_id uuid, watching boolean)
    LANGUAGE sql STABLE
    AS $$
 SELECT x.person_id,coalesce(k.watching,true) FROM (
  SELECT a.person_id FROM item_assignees a WHERE a.item_id=item
  UNION SELECT o.person_id FROM item_watchers o WHERE o.item_id=item
 ) x LEFT JOIN item_watchers k ON k.item_id=item AND k.person_id=x.person_id
$$;


ALTER FUNCTION public.item_followers(item uuid) OWNER TO postgres;

--
-- Name: items_changed(); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.items_changed() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 PERFORM announce_project(x.project_id) FROM (SELECT DISTINCT w.project_id FROM changed c JOIN work_items w ON w.id=c.item_id) x;
 RETURN NULL;
END $$;


ALTER FUNCTION public.items_changed() OWNER TO postgres;

--
-- Name: keep_app_host(); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.keep_app_host() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 UPDATE code_hosts SET address=NEW.address WHERE app AND kind=NEW.kind;
 IF NOT FOUND THEN
  INSERT INTO code_hosts(id,kind,name,address,login,sealed_token,sealed_secret,app)
  VALUES (gen_random_uuid(),NEW.kind,NEW.name,NEW.address,'','\x','\x',true);
 END IF;
 RETURN NULL;
END $$;


ALTER FUNCTION public.keep_app_host() OWNER TO postgres;

--
-- Name: keep_known_time_zone(); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.keep_known_time_zone() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 IF NEW.time_zone<>'' AND NOT known_time_zone(NEW.time_zone) THEN
  NEW.time_zone := '';
 END IF;
 RETURN NEW;
END $$;


ALTER FUNCTION public.keep_known_time_zone() OWNER TO postgres;

--
-- Name: keep_wiki_files(); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.keep_wiki_files() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 UPDATE wiki_files x SET page_id=NEW.id
 WHERE x.page_id IS NULL AND x.uploaded_by=NEW.updated_by AND x.id=ANY(text_files(NEW.body))
  AND NOT EXISTS(SELECT 1 FROM wiki_files o WHERE o.id=x.id AND o.page_id=NEW.id);
 INSERT INTO wiki_files(id,page_id,uploaded_by,version_of)
 SELECT t.id,NEW.id,NEW.updated_by,t.id FROM unnest(text_files(NEW.body)) t(id)
 WHERE file_usable(NEW.updated_by,t.id) AND NOT EXISTS(SELECT 1 FROM wiki_files o WHERE o.id=t.id AND o.page_id=NEW.id);
 RETURN NULL;
END $$;


ALTER FUNCTION public.keep_wiki_files() OWNER TO postgres;

--
-- Name: keep_wiki_version(); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.keep_wiki_version() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 INSERT INTO wiki_versions(page_id,revision,title,body,edited_by,edited_at,private_to)
 VALUES(NEW.id,NEW.revision,NEW.title,NEW.body,NEW.updated_by,NEW.updated_at,NEW.private_to)
 ON CONFLICT(page_id,revision) DO UPDATE SET private_to=CASE WHEN excluded.private_to IS NULL THEN NULL ELSE wiki_versions.private_to END;
 RETURN NULL;
END $$;


ALTER FUNCTION public.keep_wiki_version() OWNER TO postgres;

--
-- Name: keys_changed(); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.keys_changed() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 PERFORM pg_notify('key_changes','');
 RETURN NULL;
END $$;


ALTER FUNCTION public.keys_changed() OWNER TO postgres;

--
-- Name: known_time_zone(text); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.known_time_zone(zone text) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$ SELECT EXISTS(SELECT 1 FROM pg_timezone_names WHERE name=zone) $$;


ALTER FUNCTION public.known_time_zone(zone text) OWNER TO postgres;

--
-- Name: member_role_kind(); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.member_role_kind() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 NEW.role_kind := CASE WHEN (SELECT kind FROM people WHERE id=NEW.person_id)='machine' THEN 'machine' ELSE 'instance' END;
 RETURN NEW;
END $$;


ALTER FUNCTION public.member_role_kind() OWNER TO postgres;

--
-- Name: mentioned(text); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.mentioned(body text) RETURNS uuid[]
    LANGUAGE sql IMMUTABLE
    AS $$
 SELECT coalesce(array_agg(DISTINCT m[1]::uuid),'{}') FROM regexp_matches(body,
  '\[@[^]\n]+\]\(person:([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})\)','g') m
$$;


ALTER FUNCTION public.mentioned(body text) OWNER TO postgres;

--
-- Name: moved_state(uuid, uuid); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.moved_state(state uuid, project uuid) RETURNS uuid
    LANGUAGE sql STABLE
    AS $$
 SELECT t.id FROM project_states t LEFT JOIN project_states s ON s.id=state
 WHERE t.project_id=project
 ORDER BY lower(t.name)=lower(s.name) DESC NULLS LAST,t.state_group=s.state_group DESC NULLS LAST,t.position,t.id LIMIT 1
$$;


ALTER FUNCTION public.moved_state(state uuid, project uuid) OWNER TO postgres;

--
-- Name: must_link(uuid, uuid); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.must_link(provider uuid, person uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$SELECT EXISTS(SELECT 1 FROM sign_in_providers o JOIN person_roles m ON m.person_id=person
 WHERE o.id=provider AND o.enabled AND m.role<>'root' AND m.role=ANY(o.required_roles))$$;


ALTER FUNCTION public.must_link(provider uuid, person uuid) OWNER TO postgres;

--
-- Name: names_one_file(text); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.names_one_file(file_name text) RETURNS boolean
    LANGUAGE sql IMMUTABLE
    AS $_$ SELECT lower(file_name) !~ '^(image\.(png|jpe?g|gif|webp)|drawing\.excalidraw\.png)$' $_$;


ALTER FUNCTION public.names_one_file(file_name text) OWNER TO postgres;

--
-- Name: note_blocked(uuid, uuid); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.note_blocked(item uuid, who uuid) RETURNS void
    LANGUAGE plpgsql
    AS $$
DECLARE is_now boolean; is_open boolean;
BEGIN
 -- Two blockers that are completed at the same time must not both see the other one open.
 PERFORM 1 FROM work_items WHERE id=item FOR NO KEY UPDATE;
 is_now := is_blocked(item);
 UPDATE work_items w SET blocked=is_now FROM project_states s,projects p WHERE w.id=item AND s.id=w.state_id AND p.id=w.project_id AND w.blocked<>is_now
  RETURNING w.archived_at IS NULL AND p.archived_at IS NULL AND s.state_group NOT IN ('completed','cancelled') INTO is_open;
 IF is_open THEN
  INSERT INTO item_activities(item_id,actor_id,field,old_value,new_value)
   VALUES(item,who,'blocked',CASE WHEN is_now THEN 'unblocked' ELSE 'blocked' END,CASE WHEN is_now THEN 'blocked' ELSE 'unblocked' END);
 END IF;
END $$;


ALTER FUNCTION public.note_blocked(item uuid, who uuid) OWNER TO postgres;

--
-- Name: number_wiki_file(); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.number_wiki_file() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE other uuid;
DECLARE name text := (SELECT file_name FROM files WHERE id=NEW.id);
BEGIN
 NEW.version_of := coalesce(NEW.version_of, NEW.id);
 IF NEW.version_of = NEW.id AND NEW.page_id IS NOT NULL AND names_one_file(name) THEN
  SELECT f.version_of INTO other FROM wiki_files f JOIN files n ON n.id=f.id
  WHERE f.page_id = NEW.page_id AND f.id <> NEW.id AND lower(n.file_name) = lower(name) ORDER BY f.created_at DESC, f.version DESC LIMIT 1;
  NEW.version_of := coalesce(other, NEW.id);
 END IF;
 IF NEW.version_of <> NEW.id AND (TG_OP = 'INSERT' OR other IS NOT NULL) THEN
  NEW.version := 1 + coalesce((SELECT max(f.version) FROM wiki_files f WHERE f.version_of = NEW.version_of AND f.id <> NEW.id), 0);
 END IF;
 RETURN NEW;
END $$;


ALTER FUNCTION public.number_wiki_file() OWNER TO postgres;

--
-- Name: people_only(); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.people_only() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 IF EXISTS(SELECT 1 FROM people WHERE id=NEW.person_id AND machine) THEN
  RAISE EXCEPTION 'a machine cannot be assigned' USING ERRCODE='check_violation';
 END IF;
 RETURN NEW;
END $$;


ALTER FUNCTION public.people_only() OWNER TO postgres;

--
-- Name: pilot(); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.pilot() RETURNS uuid
    LANGUAGE sql IMMUTABLE
    AS $$ SELECT '00000000-0000-4000-8000-000000000001'::uuid $$;


ALTER FUNCTION public.pilot() OWNER TO postgres;

--
-- Name: pilot_on(uuid); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.pilot_on(project uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM projects p JOIN pilot_settings a ON a.enabled AND EXISTS(SELECT 1 FROM ai_accounts v WHERE v.enabled)
  LEFT JOIN pilot_project_settings s ON s.project_id=p.id WHERE p.id=project AND coalesce(s.mode,'propose')<>'off')
$$;


ALTER FUNCTION public.pilot_on(project uuid) OWNER TO postgres;

--
-- Name: plain_mentions(text); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.plain_mentions(body text) RETURNS text
    LANGUAGE sql IMMUTABLE
    AS $$
 SELECT regexp_replace(regexp_replace(body,'\[([@#][^]\n]+)\]\((?:person|item):[0-9a-f-]{36}\)','\1','g'),
  '!\[([^]\n]*)\]\(file:[0-9a-f-]{36}\)','\1','g')
$$;


ALTER FUNCTION public.plain_mentions(body text) OWNER TO postgres;

--
-- Name: project_can(uuid, uuid, text, boolean); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.project_can(project uuid, actor uuid, wanted text, even_archived boolean) RETURNS boolean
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


ALTER FUNCTION public.project_can(project uuid, actor uuid, wanted text, even_archived boolean) OWNER TO postgres;

--
-- Name: projects_changed(); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.projects_changed() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 PERFORM announce_project(x.project_id) FROM (SELECT DISTINCT c.project_id FROM changed c) x;
 RETURN NULL;
END $$;


ALTER FUNCTION public.projects_changed() OWNER TO postgres;

--
-- Name: queue_external_conversation_post(); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.queue_external_conversation_post() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 INSERT INTO external_conversation_posts(item_id,object_id,activity_id)
 SELECT l.item_id,l.object_id,NEW.id FROM item_external_conversation_links l
 WHERE l.item_id=NEW.item_id AND l.updates_by IS NOT NULL AND NEW.field IN ('state','assignee');
 RETURN NEW;
END $$;


ALTER FUNCTION public.queue_external_conversation_post() OWNER TO postgres;

--
-- Name: queue_notification(); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.queue_notification() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 IF NEW.field='comment edited' THEN
  INSERT INTO notification_queue(activity_id,recipients) VALUES(NEW.id,NEW.mentions);
 ELSE
  INSERT INTO notification_queue(activity_id) VALUES(NEW.id);
 END IF;
 RETURN NULL;
END $$;


ALTER FUNCTION public.queue_notification() OWNER TO postgres;

--
-- Name: rank_item(); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.rank_item() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 IF NEW.rank IS NULL THEN
  SELECT floor(coalesce(min(rank),2))-1 INTO NEW.rank FROM work_items WHERE project_id=NEW.project_id;
 END IF;
 RETURN NEW;
END $$;


ALTER FUNCTION public.rank_item() OWNER TO postgres;

--
-- Name: reactions_changed(); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.reactions_changed() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 PERFORM announce_project(x.project_id) FROM (
  SELECT DISTINCT w.project_id FROM changed c JOIN item_comments a ON a.id=c.comment_id JOIN work_items w ON w.id=a.item_id
 ) x;
 RETURN NULL;
END $$;


ALTER FUNCTION public.reactions_changed() OWNER TO postgres;

--
-- Name: relation_scope(); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.relation_scope() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 SELECT project_id INTO NEW.target_project_id FROM work_items WHERE id=NEW.target_id;
 RETURN NEW;
END;
$$;


ALTER FUNCTION public.relation_scope() OWNER TO postgres;

--
-- Name: retire_app_host_bot(); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.retire_app_host_bot() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 PERFORM retire_host_bot(h.id::text) FROM code_hosts h WHERE h.app AND h.kind=OLD.kind;
 RETURN NULL;
END;
$$;


ALTER FUNCTION public.retire_app_host_bot() OWNER TO postgres;

--
-- Name: retire_host_bot(text); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.retire_host_bot(which text) RETURNS void
    LANGUAGE sql
    AS $$
 WITH gone AS (UPDATE bots SET retired_at=now() WHERE connection=which AND retired_at IS NULL RETURNING person_id)
 UPDATE people u SET active=false,email='host-retired-'||u.id||'@bot.invalid' FROM gone WHERE u.id=gone.person_id;
$$;


ALTER FUNCTION public.retire_host_bot(which text) OWNER TO postgres;

--
-- Name: saved_view_slug(); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.saved_view_slug() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE
 base text;
 candidate text;
 n int := 1;
BEGIN
 IF TG_OP = 'UPDATE' AND NEW.name IS NOT DISTINCT FROM OLD.name AND NEW.slug IS NOT NULL THEN
  RETURN NEW;
 END IF;
 base := trim(both '-' FROM left(trim(both '-' FROM regexp_replace(lower(NEW.name), '[^a-z0-9]+', '-', 'g')), 60));
 base := coalesce(nullif(base, ''), 'view');
 candidate := base;
 WHILE EXISTS (SELECT 1 FROM saved_views WHERE project_id = NEW.project_id AND slug = candidate AND id <> NEW.id) LOOP
  n := n + 1;
  candidate := base || '-' || n;
 END LOOP;
 NEW.slug := candidate;
 RETURN NEW;
END $$;


ALTER FUNCTION public.saved_view_slug() OWNER TO postgres;

--
-- Name: seed_labels(uuid); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.seed_labels(pid uuid) RETURNS integer
    LANGUAGE plpgsql
    AS $$
DECLARE d workflow_label_defaults; candidate text; i integer; added integer := 0;
BEGIN
 FOR d IN SELECT * FROM workflow_label_defaults ORDER BY position LOOP
   IF EXISTS(SELECT 1 FROM labels WHERE project_id=pid AND default_key=d.default_key) THEN CONTINUE; END IF;
   candidate := d.name; i := 0;
   WHILE EXISTS(SELECT 1 FROM labels WHERE project_id=pid AND lower(name)=lower(candidate)) LOOP
     i := i+1; candidate := d.name || ' (' || i || ')';
   END LOOP;
   INSERT INTO labels(project_id,name,color,icon,position,default_key)
   VALUES(pid,candidate,d.color,d.icon,d.position,d.default_key);
   added := added+1;
 END LOOP;
 RETURN added;
END $$;


ALTER FUNCTION public.seed_labels(pid uuid) OWNER TO postgres;

--
-- Name: seed_project_view(uuid); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.seed_project_view(pid uuid) RETURNS void
    LANGUAGE sql
    AS $$
 WITH s AS (
  SELECT id,name,icon,color,state_group,position,
   CASE lower(name) WHEN 'in review' THEN 'in progress' WHEN 'review' THEN 'in progress' ELSE lower(name) END AS k
  FROM project_states WHERE project_id=pid
 ), c AS (
  SELECT k,min(position) AS pos,array_agg(id::text ORDER BY position) AS ids,bool_and(state_group='cancelled') AS hide,
   (array_agg(id::text ORDER BY (lower(name)=k) DESC,position))[1] AS id,
   (array_agg(name ORDER BY (lower(name)=k) DESC,position))[1] AS name,
   (array_agg(icon ORDER BY (lower(name)=k) DESC,position))[1] AS icon,
   (array_agg(color ORDER BY (lower(name)=k) DESC,position))[1] AS color
  FROM s GROUP BY k
 )
 INSERT INTO saved_views(project_id,owner_id,name,icon,layout,search,priority,only_mine,visibility,project_default,display)
 SELECT pid,NULL,'All work','layers','board','','',false,'project',true,
  jsonb_build_object('columns',coalesce((SELECT jsonb_agg(jsonb_build_object(
   'id',c.id,
   'name',CASE c.k WHEN 'done' THEN 'Completed' WHEN 'in progress' THEN 'Working On' ELSE c.name END,
   'icon',c.icon,'color',c.color,'states',to_jsonb(c.ids),'hidden',c.hide) ORDER BY c.pos) FROM c),'[]'::jsonb))
 WHERE NOT EXISTS(SELECT 1 FROM saved_views v WHERE v.project_id=pid AND v.project_default);
$$;


ALTER FUNCTION public.seed_project_view(pid uuid) OWNER TO postgres;

--
-- Name: seed_project_views(); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.seed_project_views() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 PERFORM seed_project_view(p) FROM (SELECT DISTINCT project_id AS p FROM added) n;
 RETURN NULL;
END $$;


ALTER FUNCTION public.seed_project_views() OWNER TO postgres;

--
-- Name: seed_state_aliases(); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.seed_state_aliases() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 IF NEW.aliases IS NULL THEN NEW.aliases=default_state_aliases(NEW.state_group); END IF;
 RETURN NEW;
END $$;


ALTER FUNCTION public.seed_state_aliases() OWNER TO postgres;

--
-- Name: standalone_file(uuid, uuid, bigint); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.standalone_file(file_id uuid, item uuid, comment bigint) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT comment IS NULL
  AND NOT EXISTS(SELECT 1 FROM item_text_version_files f WHERE f.file_id=standalone_file.file_id AND f.placement='inline')
  AND NOT EXISTS(SELECT 1 FROM work_items w WHERE w.id=item AND file_id=ANY(text_files(w.description)))
  AND NOT EXISTS(SELECT 1 FROM item_comments c WHERE c.item_id=item AND file_id=ANY(text_files(c.body)))
$$;


ALTER FUNCTION public.standalone_file(file_id uuid, item uuid, comment bigint) OWNER TO postgres;

--
-- Name: text_files(text); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.text_files(body text) RETURNS uuid[]
    LANGUAGE sql IMMUTABLE
    AS $$
 SELECT coalesce(array_agg(DISTINCT m[1]::uuid),'{}') FROM regexp_matches(body,
  '\]\(file:([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})\)','g') m
$$;


ALTER FUNCTION public.text_files(body text) OWNER TO postgres;

--
-- Name: text_mentions(uuid, uuid, text, text, uuid[]); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.text_mentions(item uuid, actor uuid, body text, before text, kept uuid[]) RETURNS uuid[]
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


ALTER FUNCTION public.text_mentions(item uuid, actor uuid, body text, before text, kept uuid[]) OWNER TO postgres;

--
-- Name: time_zone(uuid); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.time_zone(person uuid) RETURNS text
    LANGUAGE sql STABLE
    AS $$
 SELECT coalesce((SELECT nullif(p.time_zone,'') FROM people p WHERE p.id=person),current_setting('TimeZone'))
$$;


ALTER FUNCTION public.time_zone(person uuid) OWNER TO postgres;

--
-- Name: time_zones(); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.time_zones() RETURNS SETOF text
    LANGUAGE sql STABLE
    AS $$
 SELECT name FROM pg_timezone_names WHERE name ~ '^(Africa|America|Antarctica|Asia|Atlantic|Australia|Europe|Indian|Pacific)/' ORDER BY name
$$;


ALTER FUNCTION public.time_zones() OWNER TO postgres;

--
-- Name: today(uuid); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.today(person uuid) RETURNS date
    LANGUAGE sql STABLE
    AS $$
 SELECT (now() AT TIME ZONE coalesce((SELECT nullif(p.time_zone,'') FROM people p WHERE p.id=person),'UTC'))::date
$$;


ALTER FUNCTION public.today(person uuid) OWNER TO postgres;

--
-- Name: touch_item(); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.touch_item() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 UPDATE work_items SET updated_at=now() WHERE id=NEW.item_id AND updated_at<now();
 RETURN NEW;
END $$;


ALTER FUNCTION public.touch_item() OWNER TO postgres;

SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: webhooks; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.webhooks (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    owner_id uuid NOT NULL,
    name text NOT NULL,
    url text NOT NULL,
    sealed_secret bytea NOT NULL,
    events text[] NOT NULL,
    texts boolean DEFAULT false NOT NULL,
    enabled boolean DEFAULT true NOT NULL,
    all_projects boolean DEFAULT false NOT NULL,
    stopped text DEFAULT ''::text NOT NULL,
    failing_since timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT webhooks_events_check CHECK (((events <@ ARRAY['item.created'::text, 'item.changed'::text, 'comment.created'::text]) AND (cardinality(events) > 0))),
    CONSTRAINT webhooks_name_check CHECK (((char_length(name) >= 1) AND (char_length(name) <= 40))),
    CONSTRAINT webhooks_stopped_check CHECK ((stopped = ANY (ARRAY[''::text, 'gone'::text, 'failing'::text]))),
    CONSTRAINT webhooks_url_check CHECK ((char_length(url) <= 500))
);


ALTER TABLE public.webhooks OWNER TO postgres;

--
-- Name: webhook_reads(public.webhooks, uuid); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.webhook_reads(hook public.webhooks, project uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM people p WHERE p.id=hook.owner_id AND p.active) AND project_can(project,hook.owner_id,'project.read',false)
  AND EXISTS(SELECT 1 FROM projects p WHERE p.id=project)
  AND (hook.all_projects OR EXISTS(SELECT 1 FROM webhook_projects w WHERE w.webhook_id=hook.id AND w.project_id=project))
$$;


ALTER FUNCTION public.webhook_reads(hook public.webhooks, project uuid) OWNER TO postgres;

--
-- Name: account_keys; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.account_keys (
    id text NOT NULL,
    person_id uuid NOT NULL,
    secret_hash bytea NOT NULL,
    created_by text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    expires_at timestamp with time zone,
    last_used_at timestamp with time zone,
    CONSTRAINT account_keys_id_check CHECK ((char_length(id) <= 40))
);


ALTER TABLE public.account_keys OWNER TO postgres;

--
-- Name: admin_notices; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.admin_notices (
    id bigint NOT NULL,
    kind text NOT NULL,
    title text NOT NULL,
    body text DEFAULT ''::text NOT NULL,
    link text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    dismissed_at timestamp with time zone,
    CONSTRAINT admin_notices_body_check CHECK ((length(body) <= 2000)),
    CONSTRAINT admin_notices_kind_check CHECK (((length(kind) >= 1) AND (length(kind) <= 40))),
    CONSTRAINT admin_notices_title_check CHECK (((length(title) >= 1) AND (length(title) <= 200)))
);


ALTER TABLE public.admin_notices OWNER TO postgres;

--
-- Name: admin_notices_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

ALTER TABLE public.admin_notices ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.admin_notices_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: ai_account_models; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.ai_account_models (
    account_id uuid NOT NULL,
    model_id uuid NOT NULL
);


ALTER TABLE public.ai_account_models OWNER TO postgres;

--
-- Name: ai_accounts; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.ai_accounts (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    provider text NOT NULL,
    name text NOT NULL,
    sealed_key bytea NOT NULL,
    key_hint text NOT NULL,
    all_models boolean DEFAULT true NOT NULL,
    enabled boolean DEFAULT true NOT NULL,
    "position" integer NOT NULL,
    failed_at timestamp with time zone,
    failure text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ai_accounts_name_check CHECK (((char_length(name) >= 1) AND (char_length(name) <= 40))),
    CONSTRAINT ai_accounts_sealed_key_check CHECK ((sealed_key <> '\x'::bytea))
);


ALTER TABLE public.ai_accounts OWNER TO postgres;

--
-- Name: ai_models; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.ai_models (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    provider text NOT NULL,
    model text NOT NULL,
    name text DEFAULT ''::text NOT NULL,
    context_window integer,
    max_input_tokens integer,
    max_output_tokens integer,
    effort_levels jsonb,
    tools boolean,
    vision boolean,
    input_price double precision,
    output_price double precision,
    cache_read_price double precision,
    cache_write_price double precision,
    price_tiers jsonb DEFAULT '[]'::jsonb NOT NULL,
    enabled boolean DEFAULT false NOT NULL,
    origin text DEFAULT 'manual'::text NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    builtin_tools jsonb,
    compact_at integer,
    CONSTRAINT ai_models_model_check CHECK (((length(model) >= 1) AND (length(model) <= 200))),
    CONSTRAINT ai_models_name_check CHECK ((length(name) <= 200)),
    CONSTRAINT ai_models_priced_check CHECK (((NOT enabled) OR ((input_price IS NOT NULL) AND (output_price IS NOT NULL))))
);


ALTER TABLE public.ai_models OWNER TO postgres;

--
-- Name: ai_usage; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.ai_usage (
    id bigint NOT NULL,
    provider text NOT NULL,
    model text NOT NULL,
    ai_account_id uuid,
    effort text DEFAULT ''::text NOT NULL,
    status text NOT NULL,
    failure text DEFAULT ''::text NOT NULL,
    input_tokens bigint,
    output_tokens bigint,
    cache_read_tokens bigint,
    cache_write_tokens bigint,
    input_price double precision,
    output_price double precision,
    cache_read_price double precision,
    cache_write_price double precision,
    cost double precision,
    duration_ms bigint,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    failure_detail text DEFAULT ''::text NOT NULL,
    tool_calls jsonb,
    tool_cost double precision
);


ALTER TABLE public.ai_usage OWNER TO postgres;

--
-- Name: ai_usage_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

ALTER TABLE public.ai_usage ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.ai_usage_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: background_work; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.background_work (
    name text NOT NULL,
    ran_at timestamp with time zone DEFAULT now() NOT NULL,
    ok_at timestamp with time zone,
    failures integer DEFAULT 0 NOT NULL,
    doing text DEFAULT ''::text NOT NULL,
    error text DEFAULT ''::text NOT NULL,
    error_at timestamp with time zone,
    CONSTRAINT background_work_name_check CHECK (((length(name) >= 1) AND (length(name) <= 40)))
);


ALTER TABLE public.background_work OWNER TO postgres;

--
-- Name: backup_runs; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.backup_runs (
    kind text NOT NULL,
    started_at timestamp with time zone,
    finished_at timestamp with time zone,
    ok_at timestamp with time zone,
    error text DEFAULT ''::text NOT NULL,
    detail text DEFAULT ''::text NOT NULL,
    requested_at timestamp with time zone,
    notified_at timestamp with time zone,
    CONSTRAINT backup_runs_kind_check CHECK ((kind = ANY (ARRAY['database'::text, 'files'::text])))
);


ALTER TABLE public.backup_runs OWNER TO postgres;

--
-- Name: backup_settings; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.backup_settings (
    one boolean DEFAULT true NOT NULL,
    database_on boolean DEFAULT false NOT NULL,
    database_every_hours integer DEFAULT 12 NOT NULL,
    keep_by text DEFAULT 'days'::text NOT NULL,
    keep_days integer DEFAULT 14 NOT NULL,
    keep_count integer DEFAULT 14 NOT NULL,
    files_on boolean DEFAULT false NOT NULL,
    files_every_hours integer DEFAULT 12 NOT NULL,
    files_same_storage boolean DEFAULT true NOT NULL,
    changed_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT backup_settings_database_every_hours_check CHECK (((database_every_hours >= 1) AND (database_every_hours <= 168))),
    CONSTRAINT backup_settings_files_every_hours_check CHECK (((files_every_hours >= 1) AND (files_every_hours <= 168))),
    CONSTRAINT backup_settings_keep_by_check CHECK ((keep_by = ANY (ARRAY['days'::text, 'count'::text]))),
    CONSTRAINT backup_settings_keep_count_check CHECK (((keep_count >= 1) AND (keep_count <= 1000))),
    CONSTRAINT backup_settings_keep_days_check CHECK (((keep_days >= 1) AND (keep_days <= 3650))),
    CONSTRAINT backup_settings_one_check CHECK (one)
);


ALTER TABLE public.backup_settings OWNER TO postgres;

--
-- Name: backup_storages; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.backup_storages (
    purpose text NOT NULL,
    endpoint text NOT NULL,
    bucket text NOT NULL,
    region text DEFAULT ''::text NOT NULL,
    prefix text DEFAULT ''::text NOT NULL,
    addressing text DEFAULT 'path'::text NOT NULL,
    access_key text NOT NULL,
    sealed_secret bytea NOT NULL,
    CONSTRAINT backup_storages_addressing_check CHECK ((addressing = ANY (ARRAY['path'::text, 'virtual'::text]))),
    CONSTRAINT backup_storages_prefix_check CHECK ((length(prefix) <= 200)),
    CONSTRAINT backup_storages_purpose_check CHECK ((purpose = ANY (ARRAY['database'::text, 'files'::text])))
);


ALTER TABLE public.backup_storages OWNER TO postgres;

--
-- Name: bots; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.bots (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    key text NOT NULL,
    connection text,
    person_id uuid NOT NULL,
    enabled boolean DEFAULT true NOT NULL,
    retired_at timestamp with time zone
);


ALTER TABLE public.bots OWNER TO postgres;

--
-- Name: browser_notification_windows; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.browser_notification_windows (
    person_id uuid NOT NULL,
    next_at timestamp with time zone NOT NULL
);


ALTER TABLE public.browser_notification_windows OWNER TO postgres;

--
-- Name: calendar_links; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.calendar_links (
    person_id uuid NOT NULL,
    token_hash bytea NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    used_at timestamp with time zone
);


ALTER TABLE public.calendar_links OWNER TO postgres;

--
-- Name: code_host_accounts; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.code_host_accounts (
    host_id uuid NOT NULL,
    person_id uuid NOT NULL,
    login text NOT NULL,
    sealed_token bytea NOT NULL
);


ALTER TABLE public.code_host_accounts OWNER TO postgres;

--
-- Name: code_host_apps; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.code_host_apps (
    kind text NOT NULL,
    name text NOT NULL,
    installation_id bigint,
    address text NOT NULL,
    CONSTRAINT code_host_apps_installation_id_check CHECK ((installation_id > 0))
);


ALTER TABLE public.code_host_apps OWNER TO postgres;

--
-- Name: code_host_deliveries; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.code_host_deliveries (
    host_id uuid NOT NULL,
    delivery text NOT NULL,
    received_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT code_host_deliveries_delivery_check CHECK ((delivery ~ '^[A-Za-z0-9._:-]{1,100}$'::text))
);


ALTER TABLE public.code_host_deliveries OWNER TO postgres;

--
-- Name: code_host_logins; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.code_host_logins (
    site text NOT NULL,
    person_id uuid NOT NULL,
    login text NOT NULL
);


ALTER TABLE public.code_host_logins OWNER TO postgres;

--
-- Name: code_host_objects; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.code_host_objects (
    id bigint NOT NULL,
    host text NOT NULL,
    repository_id bigint NOT NULL,
    kind text NOT NULL,
    ref text NOT NULL,
    number bigint GENERATED ALWAYS AS (
CASE
    WHEN (kind = ANY (ARRAY['issue'::text, 'pull_request'::text])) THEN (ref)::bigint
    ELSE NULL::bigint
END) STORED,
    title text DEFAULT ''::text NOT NULL,
    state text DEFAULT ''::text NOT NULL,
    source_updated_at timestamp with time zone,
    CONSTRAINT code_host_objects_repository_id_check CHECK ((repository_id > 0))
);


ALTER TABLE public.code_host_objects OWNER TO postgres;

--
-- Name: code_host_objects_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

ALTER TABLE public.code_host_objects ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.code_host_objects_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: code_host_repositories; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.code_host_repositories (
    host_id uuid NOT NULL,
    repository_id bigint NOT NULL,
    name text NOT NULL,
    hook_id bigint NOT NULL,
    last_event text,
    last_event_at timestamp with time zone,
    CONSTRAINT code_host_repositories_repository_id_check CHECK ((repository_id > 0))
);


ALTER TABLE public.code_host_repositories OWNER TO postgres;

--
-- Name: code_hosts; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.code_hosts (
    id uuid NOT NULL,
    kind text NOT NULL,
    name text NOT NULL,
    address text NOT NULL,
    login text NOT NULL,
    sealed_token bytea NOT NULL,
    sealed_secret bytea NOT NULL,
    last_rejected_at timestamp with time zone,
    app boolean DEFAULT false NOT NULL
);


ALTER TABLE public.code_hosts OWNER TO postgres;

--
-- Name: comment_reactions; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.comment_reactions (
    comment_id bigint NOT NULL,
    person_id uuid NOT NULL,
    emoji text NOT NULL,
    via text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


ALTER TABLE public.comment_reactions OWNER TO postgres;

--
-- Name: cycles; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.cycles (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    name text NOT NULL,
    starts_on date NOT NULL,
    ends_on date NOT NULL,
    CONSTRAINT cycles_check CHECK ((ends_on >= starts_on))
);


ALTER TABLE public.cycles OWNER TO postgres;

--
-- Name: delivery_settings; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.delivery_settings (
    one boolean DEFAULT true NOT NULL,
    contact text DEFAULT ''::text NOT NULL,
    public_key text DEFAULT ''::text NOT NULL,
    sealed_key bytea DEFAULT '\x'::bytea NOT NULL,
    CONSTRAINT delivery_settings_one_check CHECK (one)
);


ALTER TABLE public.delivery_settings OWNER TO postgres;

--
-- Name: discarded_files; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.discarded_files (
    id uuid NOT NULL,
    due_at timestamp with time zone DEFAULT now() NOT NULL
);


ALTER TABLE public.discarded_files OWNER TO postgres;

--
-- Name: external_conversation_objects; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.external_conversation_objects (
    id bigint NOT NULL,
    provider text NOT NULL,
    channel text NOT NULL,
    thread text NOT NULL,
    message text DEFAULT ''::text NOT NULL
);


ALTER TABLE public.external_conversation_objects OWNER TO postgres;

--
-- Name: external_conversation_objects_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

ALTER TABLE public.external_conversation_objects ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.external_conversation_objects_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: external_conversation_posts; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.external_conversation_posts (
    item_id uuid NOT NULL,
    object_id bigint NOT NULL,
    activity_id bigint NOT NULL,
    shared_by uuid,
    due_at timestamp with time zone DEFAULT (now() + '00:00:20'::interval) NOT NULL,
    attempts integer DEFAULT 0 NOT NULL,
    sent_at timestamp with time zone
);


ALTER TABLE public.external_conversation_posts OWNER TO postgres;

--
-- Name: files; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.files (
    id uuid NOT NULL,
    file_name text NOT NULL,
    size_bytes bigint NOT NULL,
    media_type text DEFAULT ''::text NOT NULL,
    sha256 text DEFAULT ''::text NOT NULL,
    modified_ms bigint,
    uploaded_by uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT files_file_name_check CHECK (((length(file_name) >= 1) AND (length(file_name) <= 200))),
    CONSTRAINT files_size_bytes_check CHECK ((size_bytes >= 0))
);


ALTER TABLE public.files OWNER TO postgres;

--
-- Name: github_account_states; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.github_account_states (
    one boolean DEFAULT true NOT NULL,
    person_id uuid NOT NULL,
    state_hash bytea NOT NULL,
    sealed_verifier bytea NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    CONSTRAINT github_account_states_one_check CHECK (one)
);


ALTER TABLE public.github_account_states OWNER TO postgres;

--
-- Name: github_accounts; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.github_accounts (
    one boolean DEFAULT true NOT NULL,
    person_id uuid NOT NULL,
    github_user_id bigint NOT NULL,
    login text NOT NULL,
    sealed_token bytea NOT NULL,
    expires_at timestamp with time zone,
    CONSTRAINT github_accounts_github_user_id_check CHECK ((github_user_id > 0)),
    CONSTRAINT github_accounts_one_check CHECK (one)
);


ALTER TABLE public.github_accounts OWNER TO postgres;

--
-- Name: github_app_registration_states; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.github_app_registration_states (
    one boolean DEFAULT true NOT NULL,
    actor_id uuid NOT NULL,
    state_hash bytea NOT NULL,
    organization text NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    replace_app_id bigint,
    address text DEFAULT 'https://github.com'::text NOT NULL,
    CONSTRAINT github_app_registration_states_one_check CHECK (one),
    CONSTRAINT github_app_registration_states_replace_app_id_check CHECK ((replace_app_id > 0))
);


ALTER TABLE public.github_app_registration_states OWNER TO postgres;

--
-- Name: github_deliveries; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.github_deliveries (
    id uuid NOT NULL,
    installation_id bigint NOT NULL,
    event text NOT NULL,
    received_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT github_deliveries_event_check CHECK ((event ~ '^[a-z0-9_]{1,64}$'::text))
);


ALTER TABLE public.github_deliveries OWNER TO postgres;

--
-- Name: github_installation_deliveries; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.github_installation_deliveries (
    one boolean DEFAULT true NOT NULL,
    id uuid NOT NULL,
    CONSTRAINT github_installation_deliveries_one_check CHECK (one)
);


ALTER TABLE public.github_installation_deliveries OWNER TO postgres;

--
-- Name: github_observed_repositories; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.github_observed_repositories (
    installation_id bigint NOT NULL,
    repository_id bigint NOT NULL,
    CONSTRAINT github_observed_repositories_installation_id_check CHECK ((installation_id > 0)),
    CONSTRAINT github_observed_repositories_repository_id_check CHECK ((repository_id > 0))
);


ALTER TABLE public.github_observed_repositories OWNER TO postgres;

--
-- Name: github_registered_apps; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.github_registered_apps (
    one boolean DEFAULT true NOT NULL,
    app_id bigint NOT NULL,
    slug text NOT NULL,
    owner_id bigint NOT NULL,
    owner_login text NOT NULL,
    owner_type text NOT NULL,
    sealed_credentials bytea NOT NULL,
    approved_permissions jsonb,
    active_installation_id bigint,
    address text DEFAULT 'https://github.com'::text NOT NULL,
    CONSTRAINT github_registered_apps_one_check CHECK (one)
);


ALTER TABLE public.github_registered_apps OWNER TO postgres;

--
-- Name: github_settings; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.github_settings (
    one boolean DEFAULT true NOT NULL,
    installation_id bigint NOT NULL,
    sealed_secret bytea NOT NULL,
    revision bigint DEFAULT 1 NOT NULL,
    last_ping_at timestamp with time zone,
    last_rejected_at timestamp with time zone,
    last_rejection text,
    CONSTRAINT github_settings_installation_id_check CHECK ((installation_id > 0)),
    CONSTRAINT github_settings_last_rejection_check CHECK ((last_rejection = ANY (ARRAY['missing_signature'::text, 'invalid_signature'::text, 'signature_mismatch'::text]))),
    CONSTRAINT github_settings_one_check CHECK (one)
);


ALTER TABLE public.github_settings OWNER TO postgres;

--
-- Name: imported_comments; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.imported_comments (
    item_id uuid NOT NULL,
    source_id text NOT NULL,
    comment_id bigint NOT NULL
);


ALTER TABLE public.imported_comments OWNER TO postgres;

--
-- Name: imported_items; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.imported_items (
    project_id uuid NOT NULL,
    source text NOT NULL,
    site text NOT NULL,
    source_key text NOT NULL,
    item_id uuid NOT NULL
);


ALTER TABLE public.imported_items OWNER TO postgres;

--
-- Name: inbox_entries; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.inbox_entries (
    activity_id bigint NOT NULL,
    recipient_id uuid NOT NULL,
    read_at timestamp with time zone,
    first_activity_id bigint,
    alerted boolean DEFAULT false NOT NULL,
    shown_at timestamp with time zone,
    reaction text,
    reacted_by uuid,
    reacted_at timestamp with time zone
);


ALTER TABLE public.inbox_entries OWNER TO postgres;

--
-- Name: inbox_queue; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.inbox_queue (
    recipient_id uuid NOT NULL,
    activity_id bigint NOT NULL,
    first_activity_id bigint,
    started_at timestamp with time zone DEFAULT now() NOT NULL,
    ready_at timestamp with time zone NOT NULL
);


ALTER TABLE public.inbox_queue OWNER TO postgres;

--
-- Name: instance_history; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.instance_history (
    id bigint NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    actor text NOT NULL,
    action text NOT NULL,
    detail text DEFAULT ''::text NOT NULL,
    actor_id uuid,
    subject_id uuid
);


ALTER TABLE public.instance_history OWNER TO postgres;

--
-- Name: instance_history_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

ALTER TABLE public.instance_history ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.instance_history_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: instance_settings; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.instance_settings (
    one boolean DEFAULT true NOT NULL,
    password_login boolean DEFAULT true NOT NULL,
    setup_code bytea,
    two_step_required boolean DEFAULT false NOT NULL,
    email_failure text DEFAULT ''::text NOT NULL,
    email_failed_at timestamp with time zone,
    root_two_step boolean DEFAULT false NOT NULL,
    step_app boolean DEFAULT true NOT NULL,
    step_passkey boolean DEFAULT false NOT NULL,
    step_email boolean DEFAULT false NOT NULL,
    mcp boolean DEFAULT true NOT NULL,
    own_apps boolean DEFAULT true NOT NULL,
    calendar_links boolean DEFAULT true NOT NULL,
    name text DEFAULT ''::text NOT NULL,
    setup_open_until timestamp with time zone,
    onboarding text DEFAULT 'done'::text NOT NULL,
    secret_key_fingerprint text DEFAULT ''::text NOT NULL,
    email_settings jsonb DEFAULT '{}'::jsonb NOT NULL,
    sealed_email_secrets bytea,
    CONSTRAINT instance_settings_one_check CHECK (one)
);


ALTER TABLE public.instance_settings OWNER TO postgres;

--
-- Name: integration_errors; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.integration_errors (
    integration text NOT NULL,
    doing text NOT NULL,
    message text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT integration_errors_integration_check CHECK (((length(integration) >= 1) AND (length(integration) <= 80)))
);


ALTER TABLE public.integration_errors OWNER TO postgres;

--
-- Name: item_activities; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.item_activities (
    id bigint NOT NULL,
    item_id uuid NOT NULL,
    actor_id uuid NOT NULL,
    field text NOT NULL,
    old_value text,
    new_value text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    via text DEFAULT COALESCE(current_setting('app.via'::text, true), ''::text) NOT NULL,
    mentions uuid[] DEFAULT '{}'::uuid[] NOT NULL,
    on_behalf_of uuid,
    comment_id bigint,
    code_object_id bigint,
    CONSTRAINT item_activities_comment_row CHECK (((field <> 'comment'::text) OR (comment_id IS NOT NULL))),
    CONSTRAINT item_activities_via_check CHECK (((via = ANY (ARRAY[''::text, 'pilot'::text, 'merge'::text, 'import'::text, 'mention'::text, 'restore'::text])) OR (via ~~ 'app:_%'::text) OR (via ~~ 'conversation:_%'::text)))
);


ALTER TABLE public.item_activities OWNER TO postgres;

--
-- Name: item_activities_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

ALTER TABLE public.item_activities ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.item_activities_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: item_assignees; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.item_assignees (
    item_id uuid NOT NULL,
    person_id uuid NOT NULL
);


ALTER TABLE public.item_assignees OWNER TO postgres;

--
-- Name: item_attachments; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.item_attachments (
    id uuid NOT NULL,
    item_id uuid NOT NULL,
    uploaded_by uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    comment_id bigint,
    draft boolean DEFAULT false NOT NULL,
    deleted_at timestamp with time zone
);


ALTER TABLE public.item_attachments OWNER TO postgres;

--
-- Name: item_code_links; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.item_code_links (
    item_id uuid NOT NULL,
    object_id bigint NOT NULL,
    source text NOT NULL,
    dismissed boolean DEFAULT false NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


ALTER TABLE public.item_code_links OWNER TO postgres;

--
-- Name: item_comments; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.item_comments (
    id bigint NOT NULL,
    item_id uuid NOT NULL,
    author_id uuid NOT NULL,
    body text NOT NULL,
    reply_to bigint,
    answers bigint,
    via text DEFAULT ''::text NOT NULL,
    mentions uuid[] DEFAULT '{}'::uuid[] NOT NULL,
    on_behalf_of uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    edited_at timestamp with time zone,
    deleted_at timestamp with time zone,
    deleted_by uuid,
    CONSTRAINT item_comments_check CHECK (((answers IS NULL) OR (reply_to IS NOT NULL)))
);


ALTER TABLE public.item_comments OWNER TO postgres;

--
-- Name: item_external_conversation_links; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.item_external_conversation_links (
    item_id uuid NOT NULL,
    object_id bigint NOT NULL,
    linked_by uuid,
    linked_at timestamp with time zone DEFAULT now() NOT NULL,
    updates_by uuid
);


ALTER TABLE public.item_external_conversation_links OWNER TO postgres;

--
-- Name: item_field_values; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.item_field_values (
    project_id uuid NOT NULL,
    item_id uuid NOT NULL,
    field_id uuid NOT NULL,
    value text[] NOT NULL,
    CONSTRAINT item_field_values_value_check CHECK ((cardinality(value) > 0))
);


ALTER TABLE public.item_field_values OWNER TO postgres;

--
-- Name: item_former_keys; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.item_former_keys (
    project_id uuid NOT NULL,
    number bigint NOT NULL,
    item_id uuid NOT NULL
);


ALTER TABLE public.item_former_keys OWNER TO postgres;

--
-- Name: item_imports; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.item_imports (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    started_by uuid NOT NULL,
    source text NOT NULL,
    label text DEFAULT ''::text NOT NULL,
    phase text DEFAULT 'fetching'::text NOT NULL,
    found integer DEFAULT 0 NOT NULL,
    done integer DEFAULT 0 NOT NULL,
    created integer DEFAULT 0 NOT NULL,
    updated integer DEFAULT 0 NOT NULL,
    statuses jsonb DEFAULT '[]'::jsonb NOT NULL,
    mapping jsonb,
    people_missing text[] DEFAULT '{}'::text[] NOT NULL,
    skipped jsonb DEFAULT '[]'::jsonb NOT NULL,
    columns jsonb,
    error text DEFAULT ''::text NOT NULL,
    stop_asked boolean DEFAULT false NOT NULL,
    started_at timestamp with time zone DEFAULT now() NOT NULL,
    alive_at timestamp with time zone DEFAULT now() NOT NULL,
    finished_at timestamp with time zone,
    inputs jsonb DEFAULT '{}'::jsonb NOT NULL,
    CONSTRAINT item_imports_label_check CHECK ((length(label) <= 300)),
    CONSTRAINT item_imports_phase_check CHECK ((phase = ANY (ARRAY['fetching'::text, 'mapping'::text, 'importing'::text, 'done'::text, 'failed'::text, 'stopped'::text]))),
    CONSTRAINT item_imports_source_check CHECK ((source ~ '^[a-z0-9]{1,40}$'::text))
);


ALTER TABLE public.item_imports OWNER TO postgres;

--
-- Name: item_labels; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.item_labels (
    project_id uuid NOT NULL,
    item_id uuid NOT NULL,
    label_id uuid NOT NULL
);


ALTER TABLE public.item_labels OWNER TO postgres;

--
-- Name: item_links; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.item_links (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    item_id uuid NOT NULL,
    title text,
    url text NOT NULL,
    added_by uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT item_links_title_check CHECK (((length(title) >= 1) AND (length(title) <= 200))),
    CONSTRAINT item_links_url_check CHECK (((octet_length(url) >= 1) AND (octet_length(url) <= 2048)))
);


ALTER TABLE public.item_links OWNER TO postgres;

--
-- Name: item_merge_rules; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.item_merge_rules (
    item_id uuid NOT NULL,
    set_by uuid NOT NULL
);


ALTER TABLE public.item_merge_rules OWNER TO postgres;

--
-- Name: item_relations; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.item_relations (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    source_id uuid NOT NULL,
    target_id uuid NOT NULL,
    kind text NOT NULL,
    duplicate_item_id uuid,
    target_project_id uuid NOT NULL,
    CONSTRAINT item_relations_check CHECK ((source_id <> target_id)),
    CONSTRAINT item_relations_check1 CHECK (((kind <> ALL (ARRAY['related'::text, 'duplicate'::text])) OR (source_id < target_id))),
    CONSTRAINT item_relations_check2 CHECK (((duplicate_item_id IS NULL) OR ((kind = 'duplicate'::text) AND ((duplicate_item_id = source_id) OR (duplicate_item_id = target_id))))),
    CONSTRAINT item_relations_kind_check CHECK ((kind = ANY (ARRAY['blocks'::text, 'implements'::text, 'related'::text, 'duplicate'::text, 'parent'::text])))
);


ALTER TABLE public.item_relations OWNER TO postgres;

--
-- Name: item_reminders; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.item_reminders (
    item_id uuid NOT NULL,
    kind text NOT NULL,
    due_on date NOT NULL,
    person_id uuid NOT NULL,
    CONSTRAINT item_reminders_kind_check CHECK ((kind = ANY (ARRAY['due soon'::text, 'overdue'::text])))
);


ALTER TABLE public.item_reminders OWNER TO postgres;

--
-- Name: item_templates; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.item_templates (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    name text NOT NULL,
    title text DEFAULT ''::text NOT NULL,
    priority text NOT NULL,
    description text DEFAULT ''::text NOT NULL,
    label_ids uuid[] DEFAULT '{}'::uuid[] NOT NULL,
    CONSTRAINT item_templates_name_check CHECK (((length(name) >= 1) AND (length(name) <= 120))),
    CONSTRAINT item_templates_priority_check CHECK ((priority = ANY (ARRAY['urgent'::text, 'high'::text, 'medium'::text, 'low'::text, 'none'::text]))),
    CONSTRAINT item_templates_title_check CHECK ((length(title) <= 250))
);


ALTER TABLE public.item_templates OWNER TO postgres;

--
-- Name: item_text_version_files; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.item_text_version_files (
    version_id bigint NOT NULL,
    file_id uuid NOT NULL,
    placement text NOT NULL
);


ALTER TABLE public.item_text_version_files OWNER TO postgres;

--
-- Name: item_text_versions; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.item_text_versions (
    id bigint NOT NULL,
    item_id uuid NOT NULL,
    comment_id bigint,
    version integer NOT NULL,
    body text NOT NULL,
    edited_by uuid NOT NULL,
    edited_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT item_text_versions_version_check CHECK ((version >= 1))
);


ALTER TABLE public.item_text_versions OWNER TO postgres;

--
-- Name: item_text_versions_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

ALTER TABLE public.item_text_versions ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.item_text_versions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: item_watchers; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.item_watchers (
    item_id uuid NOT NULL,
    person_id uuid NOT NULL,
    watching boolean NOT NULL
);


ALTER TABLE public.item_watchers OWNER TO postgres;

--
-- Name: labels; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.labels (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    name text NOT NULL,
    color text NOT NULL,
    "position" integer DEFAULT 0 NOT NULL,
    default_key text,
    icon text DEFAULT 'tag'::text NOT NULL
);


ALTER TABLE public.labels OWNER TO postgres;

--
-- Name: live_change_settings; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.live_change_settings (
    person_id uuid NOT NULL,
    show_on_board boolean DEFAULT true NOT NULL,
    sound boolean DEFAULT false NOT NULL,
    sound_minutes integer DEFAULT 5 NOT NULL,
    CONSTRAINT live_change_settings_sound_minutes_check CHECK ((sound_minutes = ANY (ARRAY[1, 5, 15])))
);


ALTER TABLE public.live_change_settings OWNER TO postgres;

--
-- Name: missing_backup_files; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.missing_backup_files (
    key text NOT NULL,
    gone_at timestamp with time zone DEFAULT now() NOT NULL
);


ALTER TABLE public.missing_backup_files OWNER TO postgres;

--
-- Name: missing_files; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.missing_files (
    id uuid NOT NULL
);


ALTER TABLE public.missing_files OWNER TO postgres;

--
-- Name: modules; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.modules (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    name text NOT NULL
);


ALTER TABLE public.modules OWNER TO postgres;

--
-- Name: notification_accounts; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.notification_accounts (
    person_id uuid NOT NULL,
    provider text NOT NULL
);


ALTER TABLE public.notification_accounts OWNER TO postgres;

--
-- Name: notification_channel_settings; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.notification_channel_settings (
    id bigint NOT NULL,
    person_id uuid,
    provider text NOT NULL,
    reminders boolean DEFAULT false NOT NULL
);


ALTER TABLE public.notification_channel_settings OWNER TO postgres;

--
-- Name: notification_channel_settings_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

ALTER TABLE public.notification_channel_settings ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.notification_channel_settings_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: notification_channels; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.notification_channels (
    provider text NOT NULL,
    enabled boolean DEFAULT true NOT NULL,
    hidden boolean DEFAULT false NOT NULL,
    keeps boolean DEFAULT false NOT NULL,
    needs_account boolean DEFAULT false NOT NULL,
    least_minutes integer DEFAULT 0 NOT NULL,
    gather_seconds integer DEFAULT 0 NOT NULL,
    bundle text DEFAULT ''::text NOT NULL,
    digests text[] DEFAULT '{}'::text[] NOT NULL,
    ready boolean DEFAULT true NOT NULL
);


ALTER TABLE public.notification_channels OWNER TO postgres;

--
-- Name: notification_deliveries; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.notification_deliveries (
    person_id uuid NOT NULL,
    activity_id bigint NOT NULL,
    due_at timestamp with time zone DEFAULT (now() + '00:00:20'::interval) NOT NULL,
    attempts integer DEFAULT 0 NOT NULL,
    provider text NOT NULL,
    batch_started timestamp with time zone DEFAULT now() NOT NULL,
    minutes integer DEFAULT 0,
    schedule text DEFAULT 'every_minute'::text NOT NULL,
    day smallint,
    at time without time zone
);


ALTER TABLE public.notification_deliveries OWNER TO postgres;

--
-- Name: notification_queue; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.notification_queue (
    id bigint NOT NULL,
    activity_id bigint NOT NULL,
    recipients uuid[]
);


ALTER TABLE public.notification_queue OWNER TO postgres;

--
-- Name: notification_queue_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

ALTER TABLE public.notification_queue ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.notification_queue_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: notification_rules; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.notification_rules (
    place_id bigint NOT NULL,
    "position" integer NOT NULL,
    minutes integer,
    events text[] DEFAULT '{}'::text[] NOT NULL,
    priorities text[] DEFAULT '{}'::text[] NOT NULL,
    relations text[] DEFAULT '{}'::text[] NOT NULL,
    projects uuid[] DEFAULT '{}'::uuid[] NOT NULL,
    scope text DEFAULT 'all'::text NOT NULL,
    enabled boolean DEFAULT true NOT NULL,
    schedule text DEFAULT 'every_minute'::text NOT NULL,
    day smallint,
    at time without time zone,
    CONSTRAINT notification_rules_events CHECK ((events <> '{}'::text[]))
);


ALTER TABLE public.notification_rules OWNER TO postgres;

--
-- Name: oauth_apps; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.oauth_apps (
    id text NOT NULL,
    kind text NOT NULL,
    name text NOT NULL,
    redirects text[] DEFAULT '{}'::text[] NOT NULL,
    machine_id uuid,
    ends_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    rights text[] DEFAULT '{}'::text[] NOT NULL,
    owner_id uuid,
    CONSTRAINT oauth_apps_check CHECK (((kind = 'machine'::text) = (machine_id IS NOT NULL))),
    CONSTRAINT oauth_apps_kind_check CHECK ((kind = ANY (ARRAY['web'::text, 'registered'::text, 'address'::text, 'machine'::text])))
);


ALTER TABLE public.oauth_apps OWNER TO postgres;

--
-- Name: oauth_codes; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.oauth_codes (
    code_hash bytea NOT NULL,
    app_id text NOT NULL,
    person_id uuid NOT NULL,
    redirect text NOT NULL,
    challenge text NOT NULL,
    used boolean DEFAULT false NOT NULL,
    grant_id uuid,
    expires_at timestamp with time zone DEFAULT (now() + '00:01:00'::interval) NOT NULL,
    only_mcp boolean DEFAULT false NOT NULL,
    rights text[] DEFAULT '{}'::text[] NOT NULL
);


ALTER TABLE public.oauth_codes OWNER TO postgres;

--
-- Name: oauth_grants; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.oauth_grants (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    app_id text NOT NULL,
    person_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    idle_until timestamp with time zone DEFAULT (now() + '4 days'::interval) NOT NULL,
    expires_at timestamp with time zone DEFAULT (now() + '30 days'::interval) NOT NULL,
    proved_at timestamp with time zone,
    only_mcp boolean DEFAULT false NOT NULL,
    rights text[] DEFAULT '{}'::text[] NOT NULL,
    provider_id uuid,
    provider_session text,
    sealed_id_token bytea,
    sealed_refresh_token bytea,
    provider_checked_at timestamp with time zone,
    device text
);


ALTER TABLE public.oauth_grants OWNER TO postgres;

--
-- Name: oauth_secrets; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.oauth_secrets (
    hash bytea NOT NULL,
    app_id text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    expires_at timestamp with time zone
);


ALTER TABLE public.oauth_secrets OWNER TO postgres;

--
-- Name: oauth_tokens; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.oauth_tokens (
    token_hash bytea NOT NULL,
    grant_id uuid NOT NULL,
    refresh boolean NOT NULL,
    replaced_at timestamp with time zone,
    expires_at timestamp with time zone NOT NULL
);


ALTER TABLE public.oauth_tokens OWNER TO postgres;

--
-- Name: passkeys; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.passkeys (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    person_id uuid NOT NULL,
    name text NOT NULL,
    credential_id bytea NOT NULL,
    credential jsonb NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    used_at timestamp with time zone,
    CONSTRAINT passkeys_name_check CHECK (((length(name) >= 1) AND (length(name) <= 60)))
);


ALTER TABLE public.passkeys OWNER TO postgres;

--
-- Name: password_links; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.password_links (
    token_hash bytea NOT NULL,
    person_id uuid NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    by_email boolean DEFAULT false NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


ALTER TABLE public.password_links OWNER TO postgres;

--
-- Name: pending_sign_in_links; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.pending_sign_in_links (
    token_hash bytea NOT NULL,
    provider_id uuid NOT NULL,
    person_id uuid NOT NULL,
    issuer text NOT NULL,
    subject text NOT NULL,
    account text DEFAULT ''::text NOT NULL,
    expires_at timestamp with time zone DEFAULT (now() + '00:10:00'::interval) NOT NULL
);


ALTER TABLE public.pending_sign_in_links OWNER TO postgres;

--
-- Name: people; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.people (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    email text NOT NULL,
    name text NOT NULL,
    password_hash text,
    active boolean DEFAULT true NOT NULL,
    username text,
    machine boolean DEFAULT false NOT NULL,
    deleted_at timestamp with time zone,
    kind text DEFAULT 'person'::text NOT NULL,
    password_allowed boolean DEFAULT true NOT NULL,
    time_zone text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    welcomed_at timestamp with time zone,
    pilot_memory boolean DEFAULT true NOT NULL,
    CONSTRAINT deleted_is_off CHECK (((deleted_at IS NULL) OR (NOT active))),
    CONSTRAINT machine_without_password CHECK (((NOT machine) OR (password_hash IS NULL))),
    CONSTRAINT people_email_check CHECK ((email = lower(email))),
    CONSTRAINT people_kind CHECK (((kind <> 'person'::text) = machine)),
    CONSTRAINT people_kind_check CHECK ((kind = ANY (ARRAY['person'::text, 'machine'::text, 'bot'::text, 'system'::text]))),
    CONSTRAINT people_username_check CHECK ((username ~ '^[a-z0-9][a-z0-9._-]{1,39}$'::text))
);


ALTER TABLE public.people OWNER TO postgres;

--
-- Name: person_roles; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.person_roles (
    person_id uuid NOT NULL,
    role text NOT NULL,
    provider_id uuid,
    role_kind text NOT NULL
);


ALTER TABLE public.person_roles OWNER TO postgres;

--
-- Name: pilot_actions; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.pilot_actions (
    id uuid NOT NULL,
    session_id uuid NOT NULL,
    call_id text NOT NULL,
    "position" integer NOT NULL,
    project_id uuid,
    item_id uuid,
    input jsonb NOT NULL,
    status text DEFAULT 'open'::text NOT NULL,
    activity bigint[] DEFAULT '{}'::bigint[] NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    kind text DEFAULT 'update_item'::text NOT NULL,
    request_id bigint,
    needs uuid[] DEFAULT '{}'::uuid[] NOT NULL,
    needs_approval boolean DEFAULT true NOT NULL,
    reason text DEFAULT ''::text NOT NULL,
    result jsonb,
    failure text DEFAULT ''::text NOT NULL,
    expires_at timestamp with time zone NOT NULL
);


ALTER TABLE public.pilot_actions OWNER TO postgres;

--
-- Name: pilot_connection_access; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.pilot_connection_access (
    connection_id uuid NOT NULL,
    role_kind text GENERATED ALWAYS AS ('instance'::text) STORED NOT NULL,
    role text,
    person_id uuid,
    CONSTRAINT pilot_connection_access_check CHECK ((num_nonnulls(role, person_id) = 1))
);


ALTER TABLE public.pilot_connection_access OWNER TO postgres;

--
-- Name: pilot_connection_accounts; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.pilot_connection_accounts (
    connection_id uuid NOT NULL,
    person_id uuid NOT NULL,
    sealed_token bytea NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


ALTER TABLE public.pilot_connection_accounts OWNER TO postgres;

--
-- Name: pilot_connection_projects; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.pilot_connection_projects (
    connection_id uuid NOT NULL,
    project_id uuid NOT NULL
);


ALTER TABLE public.pilot_connection_projects OWNER TO postgres;

--
-- Name: pilot_connection_states; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.pilot_connection_states (
    state_hash bytea NOT NULL,
    connection_id uuid NOT NULL,
    person_id uuid NOT NULL,
    sealed bytea NOT NULL,
    expires_at timestamp with time zone DEFAULT (now() + '00:10:00'::interval) NOT NULL
);


ALTER TABLE public.pilot_connection_states OWNER TO postgres;

--
-- Name: pilot_connection_tool_access; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.pilot_connection_tool_access (
    connection_id uuid NOT NULL,
    tool text NOT NULL,
    role_kind text GENERATED ALWAYS AS ('instance'::text) STORED NOT NULL,
    role text NOT NULL,
    CONSTRAINT pilot_connection_tool_access_tool_check CHECK ((char_length(tool) <= 4000))
);


ALTER TABLE public.pilot_connection_tool_access OWNER TO postgres;

--
-- Name: pilot_connections; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.pilot_connections (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    name text NOT NULL,
    url text NOT NULL,
    sign_in text NOT NULL,
    sealed_app bytea,
    enabled boolean DEFAULT true NOT NULL,
    for_everyone boolean DEFAULT false NOT NULL,
    all_projects boolean DEFAULT true NOT NULL,
    tools jsonb DEFAULT '[]'::jsonb NOT NULL,
    loaded_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    sealed_headers bytea,
    own_form jsonb DEFAULT '{}'::jsonb NOT NULL,
    scopes text DEFAULT ''::text NOT NULL,
    authorize_url text DEFAULT ''::text NOT NULL,
    token_url text DEFAULT ''::text NOT NULL,
    CONSTRAINT pilot_connections_authorize_url_check CHECK ((char_length(authorize_url) <= 500)),
    CONSTRAINT pilot_connections_check CHECK (((NOT for_everyone) OR (sign_in <> ALL (ARRAY['personal'::text, 'own_key'::text])))),
    CONSTRAINT pilot_connections_name_check CHECK (((char_length(name) >= 1) AND (char_length(name) <= 40))),
    CONSTRAINT pilot_connections_scopes_check CHECK ((char_length(scopes) <= 1000)),
    CONSTRAINT pilot_connections_sign_in_check CHECK ((sign_in = ANY (ARRAY['none'::text, 'key'::text, 'own_key'::text, 'personal'::text, 'app'::text]))),
    CONSTRAINT pilot_connections_token_url_check CHECK ((char_length(token_url) <= 500)),
    CONSTRAINT pilot_connections_url_check CHECK ((char_length(url) <= 500))
);


ALTER TABLE public.pilot_connections OWNER TO postgres;

--
-- Name: pilot_counts; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.pilot_counts (
    day date DEFAULT ((now() AT TIME ZONE 'UTC'::text))::date NOT NULL,
    topic text NOT NULL,
    name text NOT NULL,
    count bigint DEFAULT 1 NOT NULL,
    CONSTRAINT pilot_counts_name_check CHECK ((length(name) <= 40)),
    CONSTRAINT pilot_counts_topic_check CHECK (((topic = ANY (ARRAY['request'::text, 'suggestion'::text])) OR (topic ~~ 'conversation:_%'::text)))
);


ALTER TABLE public.pilot_counts OWNER TO postgres;

--
-- Name: pilot_memories; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.pilot_memories (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    person_id uuid NOT NULL,
    text text NOT NULL,
    projects uuid[] DEFAULT '{}'::uuid[] NOT NULL,
    item_id uuid,
    surface text DEFAULT ''::text NOT NULL,
    source jsonb,
    session_id uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    used_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT pilot_memories_source_check CHECK (((source IS NULL) OR (jsonb_typeof(source) = 'object'::text))),
    CONSTRAINT pilot_memories_text_check CHECK (((length(text) >= 1) AND (length(text) <= 500)))
);


ALTER TABLE public.pilot_memories OWNER TO postgres;

--
-- Name: pilot_messages; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.pilot_messages (
    id bigint NOT NULL,
    session_id uuid NOT NULL,
    role text NOT NULL,
    content json NOT NULL,
    ending text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    summary jsonb,
    source_hash bytea,
    request_id bigint,
    covers_id bigint,
    origin jsonb,
    state text DEFAULT ''::text NOT NULL,
    text text DEFAULT ''::text NOT NULL,
    audience text DEFAULT 'private'::text NOT NULL,
    refers_session_id uuid,
    refers_until_id bigint,
    CONSTRAINT pilot_messages_origin_check CHECK (((origin IS NULL) OR (jsonb_typeof(origin) = 'object'::text)))
);


ALTER TABLE public.pilot_messages OWNER TO postgres;

--
-- Name: pilot_messages_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

ALTER TABLE public.pilot_messages ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.pilot_messages_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: pilot_project_settings; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.pilot_project_settings (
    project_id uuid NOT NULL,
    mode text NOT NULL,
    read_files boolean DEFAULT false NOT NULL,
    read_code boolean DEFAULT false NOT NULL,
    read_source boolean DEFAULT false NOT NULL,
    in_comments boolean DEFAULT true NOT NULL,
    CONSTRAINT pilot_project_settings_mode_check CHECK ((mode = ANY (ARRAY['off'::text, 'read'::text, 'propose'::text, 'act'::text])))
);


ALTER TABLE public.pilot_project_settings OWNER TO postgres;

--
-- Name: pilot_ratings; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.pilot_ratings (
    id bigint NOT NULL,
    message_id bigint,
    good boolean NOT NULL,
    reason text DEFAULT ''::text NOT NULL,
    note text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT pilot_ratings_note_check CHECK ((length(note) <= 500)),
    CONSTRAINT pilot_ratings_reason_check CHECK ((reason = ANY (ARRAY[''::text, 'wrong'::text, 'missing'::text, 'long'::text, 'other'::text])))
);


ALTER TABLE public.pilot_ratings OWNER TO postgres;

--
-- Name: pilot_ratings_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

ALTER TABLE public.pilot_ratings ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.pilot_ratings_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: pilot_replies; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.pilot_replies (
    question_id bigint NOT NULL,
    answer_id bigint,
    request_id bigint
);


ALTER TABLE public.pilot_replies OWNER TO postgres;

--
-- Name: pilot_request_calls; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.pilot_request_calls (
    usage_id bigint NOT NULL,
    request_id bigint NOT NULL
);


ALTER TABLE public.pilot_request_calls OWNER TO postgres;

--
-- Name: pilot_requests; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.pilot_requests (
    id bigint NOT NULL,
    person_id uuid NOT NULL,
    project_id uuid,
    session_id uuid,
    status text DEFAULT 'running'::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    ended_at timestamp with time zone,
    surface text NOT NULL,
    kind text NOT NULL,
    research boolean DEFAULT false NOT NULL,
    delivered jsonb,
    trigger text DEFAULT 'message'::text NOT NULL,
    failure text DEFAULT ''::text NOT NULL,
    model_list text DEFAULT 'chat'::text NOT NULL,
    sub boolean DEFAULT false NOT NULL,
    private_context boolean DEFAULT false NOT NULL,
    question_kind text,
    CONSTRAINT pilot_requests_delivered_check CHECK (((delivered IS NULL) OR (jsonb_typeof(delivered) = 'object'::text)))
);


ALTER TABLE public.pilot_requests OWNER TO postgres;

--
-- Name: pilot_requests_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

ALTER TABLE public.pilot_requests ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.pilot_requests_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: pilot_session_files; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.pilot_session_files (
    id uuid NOT NULL,
    session_id uuid NOT NULL
);


ALTER TABLE public.pilot_session_files OWNER TO postgres;

--
-- Name: pilot_session_projects; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.pilot_session_projects (
    session_id uuid NOT NULL,
    project_id uuid NOT NULL
);


ALTER TABLE public.pilot_session_projects OWNER TO postgres;

--
-- Name: pilot_sessions; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.pilot_sessions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    person_id uuid NOT NULL,
    title text DEFAULT ''::text NOT NULL,
    scope uuid[],
    item_id uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    used_at timestamp with time zone DEFAULT now() NOT NULL,
    read_only boolean DEFAULT false NOT NULL,
    page_id uuid,
    research boolean DEFAULT false NOT NULL,
    working_until timestamp with time zone,
    working_on bigint,
    surface text DEFAULT 'chat'::text NOT NULL,
    archived_at timestamp with time zone,
    seen_at timestamp with time zone DEFAULT now() NOT NULL,
    model_id uuid,
    effort text DEFAULT ''::text NOT NULL,
    context_tokens integer,
    context_estimated boolean DEFAULT true NOT NULL,
    web boolean DEFAULT false NOT NULL,
    place_key text DEFAULT ''::text NOT NULL,
    place jsonb,
    parent_id uuid,
    CONSTRAINT pilot_sessions_place_check CHECK (((place IS NULL) OR (jsonb_typeof(place) = 'object'::text))),
    CONSTRAINT pilot_sessions_place_key_check CHECK ((length(place_key) <= 300)),
    CONSTRAINT pilot_sessions_surface_check CHECK ((length(surface) <= 60)),
    CONSTRAINT pilot_sessions_title_check CHECK ((length(title) <= 120))
);


ALTER TABLE public.pilot_sessions OWNER TO postgres;

--
-- Name: pilot_settings; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.pilot_settings (
    one boolean DEFAULT true NOT NULL,
    enabled boolean DEFAULT false NOT NULL,
    web_mode text DEFAULT 'off'::text NOT NULL,
    web_sites text[] DEFAULT '{}'::text[] NOT NULL,
    chat_instructions text DEFAULT ''::text NOT NULL,
    summary_instructions text DEFAULT ''::text NOT NULL,
    archived_days integer DEFAULT 90 NOT NULL,
    person_daily_allowance double precision DEFAULT 2,
    person_monthly_allowance double precision,
    team_monthly_allowance double precision DEFAULT 50,
    session_gap_hours integer DEFAULT 12 NOT NULL,
    waiting_messages integer DEFAULT 10 NOT NULL,
    sessions_at_once integer DEFAULT 15 NOT NULL,
    restart_resume_minutes integer DEFAULT 5 NOT NULL,
    create_card_hours integer DEFAULT 6 NOT NULL,
    card_hours integer DEFAULT 24 NOT NULL,
    card_refresh_minutes integer DEFAULT 15 NOT NULL,
    highest_mode text DEFAULT 'act'::text NOT NULL,
    post_retry_minutes integer DEFAULT 5 NOT NULL,
    sub_sessions integer DEFAULT 5 NOT NULL,
    advisor_at_once integer DEFAULT 3 NOT NULL,
    answer_minutes integer DEFAULT 10 NOT NULL,
    collector_minutes integer DEFAULT 15 NOT NULL,
    progress_minutes integer DEFAULT 5 NOT NULL,
    memory boolean DEFAULT true NOT NULL,
    memory_limit integer DEFAULT 200 NOT NULL,
    surfaces_off text[] DEFAULT '{}'::text[] NOT NULL,
    nearby_exchanges integer DEFAULT 3 NOT NULL,
    nearby_hours integer DEFAULT 24 NOT NULL,
    helper_tokens bigint DEFAULT 2000000 NOT NULL,
    answer_lookups integer DEFAULT 15 NOT NULL,
    sub_session_lookups integer DEFAULT 150 NOT NULL,
    answer_tokens bigint DEFAULT 4000000 NOT NULL,
    sub_session_minutes integer DEFAULT 30 NOT NULL,
    CONSTRAINT pilot_settings_advisor_at_once_check CHECK (((advisor_at_once >= 0) AND (advisor_at_once <= 20))),
    CONSTRAINT pilot_settings_allowances_check CHECK (((COALESCE(person_daily_allowance, (0)::double precision) >= (0)::double precision) AND (COALESCE(person_monthly_allowance, (0)::double precision) >= (0)::double precision) AND (COALESCE(team_monthly_allowance, (0)::double precision) >= (0)::double precision))),
    CONSTRAINT pilot_settings_answer_lookups_check CHECK (((answer_lookups >= 1) AND (answer_lookups <= 200))),
    CONSTRAINT pilot_settings_answer_minutes_check CHECK (((answer_minutes >= 1) AND (answer_minutes <= 60))),
    CONSTRAINT pilot_settings_answer_tokens_check CHECK (((answer_tokens >= 100000) AND (answer_tokens <= 100000000))),
    CONSTRAINT pilot_settings_archived_days_check CHECK (((archived_days >= 1) AND (archived_days <= 3650))),
    CONSTRAINT pilot_settings_card_hours_check CHECK (((card_hours >= 1) AND (card_hours <= 720))),
    CONSTRAINT pilot_settings_card_refresh_minutes_check CHECK (((card_refresh_minutes >= 1) AND (card_refresh_minutes <= 1440))),
    CONSTRAINT pilot_settings_chat_instructions_check CHECK ((length(chat_instructions) <= 4000)),
    CONSTRAINT pilot_settings_collector_minutes_check CHECK (((collector_minutes >= 1) AND (collector_minutes <= 120))),
    CONSTRAINT pilot_settings_create_card_hours_check CHECK (((create_card_hours >= 1) AND (create_card_hours <= 720))),
    CONSTRAINT pilot_settings_helper_tokens_check CHECK (((helper_tokens >= 0) AND (helper_tokens <= 100000000))),
    CONSTRAINT pilot_settings_highest_mode_check CHECK ((highest_mode = ANY (ARRAY['read'::text, 'propose'::text, 'act'::text]))),
    CONSTRAINT pilot_settings_memory_limit_check CHECK (((memory_limit >= 1) AND (memory_limit <= 2000))),
    CONSTRAINT pilot_settings_nearby_exchanges_check CHECK (((nearby_exchanges >= 0) AND (nearby_exchanges <= 10))),
    CONSTRAINT pilot_settings_nearby_hours_check CHECK (((nearby_hours >= 1) AND (nearby_hours <= 720))),
    CONSTRAINT pilot_settings_one_check CHECK (one),
    CONSTRAINT pilot_settings_post_retry_minutes_check CHECK (((post_retry_minutes >= 0) AND (post_retry_minutes <= 60))),
    CONSTRAINT pilot_settings_progress_minutes_check CHECK (((progress_minutes >= 0) AND (progress_minutes <= 60))),
    CONSTRAINT pilot_settings_restart_resume_minutes_check CHECK (((restart_resume_minutes >= 0) AND (restart_resume_minutes <= 60))),
    CONSTRAINT pilot_settings_session_gap_hours_check CHECK (((session_gap_hours >= 1) AND (session_gap_hours <= 720))),
    CONSTRAINT pilot_settings_sessions_at_once_check CHECK (((sessions_at_once >= 1) AND (sessions_at_once <= 100))),
    CONSTRAINT pilot_settings_sub_session_lookups_check CHECK (((sub_session_lookups >= 1) AND (sub_session_lookups <= 1000))),
    CONSTRAINT pilot_settings_sub_session_minutes_check CHECK (((sub_session_minutes >= 1) AND (sub_session_minutes <= 240))),
    CONSTRAINT pilot_settings_sub_sessions_check CHECK (((sub_sessions >= 0) AND (sub_sessions <= 20))),
    CONSTRAINT pilot_settings_summary_instructions_check CHECK ((length(summary_instructions) <= 4000)),
    CONSTRAINT pilot_settings_waiting_messages_check CHECK (((waiting_messages >= 1) AND (waiting_messages <= 100))),
    CONSTRAINT pilot_settings_web_mode_check CHECK ((web_mode = ANY (ARRAY['off'::text, 'list'::text, 'any'::text])))
);


ALTER TABLE public.pilot_settings OWNER TO postgres;

--
-- Name: pilot_task_models; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.pilot_task_models (
    task text NOT NULL,
    model_id uuid NOT NULL,
    effort text DEFAULT ''::text NOT NULL,
    rank integer NOT NULL,
    CONSTRAINT pilot_task_models_effort_check CHECK ((length(effort) <= 20))
);


ALTER TABLE public.pilot_task_models OWNER TO postgres;

--
-- Name: pilot_tool_calls; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.pilot_tool_calls (
    id bigint NOT NULL,
    connection_id uuid,
    connection_name text NOT NULL,
    tool text NOT NULL,
    tool_title text NOT NULL,
    person_id uuid,
    outcome text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT pilot_tool_calls_connection_name_check CHECK ((char_length(connection_name) <= 40)),
    CONSTRAINT pilot_tool_calls_tool_check CHECK ((char_length(tool) <= 4000)),
    CONSTRAINT pilot_tool_calls_tool_title_check CHECK ((char_length(tool_title) <= 4000))
);


ALTER TABLE public.pilot_tool_calls OWNER TO postgres;

--
-- Name: pilot_tool_calls_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

ALTER TABLE public.pilot_tool_calls ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.pilot_tool_calls_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: project_counters; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.project_counters (
    project_id uuid NOT NULL,
    last_number bigint NOT NULL
);


ALTER TABLE public.project_counters OWNER TO postgres;

--
-- Name: project_field_options; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.project_field_options (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    field_id uuid NOT NULL,
    name text NOT NULL,
    "position" integer DEFAULT 0 NOT NULL,
    archived boolean DEFAULT false NOT NULL,
    CONSTRAINT project_field_options_name_check CHECK (((char_length(name) >= 1) AND (char_length(name) <= 60)))
);


ALTER TABLE public.project_field_options OWNER TO postgres;

--
-- Name: project_fields; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.project_fields (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    name text NOT NULL,
    kind text NOT NULL,
    hint text DEFAULT ''::text NOT NULL,
    "position" integer DEFAULT 0 NOT NULL,
    archived_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT project_fields_hint_check CHECK ((char_length(hint) <= 200)),
    CONSTRAINT project_fields_kind_check CHECK ((kind = ANY (ARRAY['text'::text, 'number'::text, 'date'::text, 'choice'::text, 'choices'::text, 'person'::text, 'checkbox'::text, 'link'::text]))),
    CONSTRAINT project_fields_name_check CHECK (((char_length(name) >= 1) AND (char_length(name) <= 40)))
);


ALTER TABLE public.project_fields OWNER TO postgres;

--
-- Name: project_members; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.project_members (
    project_id uuid NOT NULL,
    person_id uuid NOT NULL,
    role text NOT NULL,
    role_kind text GENERATED ALWAYS AS ('project'::text) STORED NOT NULL
);


ALTER TABLE public.project_members OWNER TO postgres;

--
-- Name: project_repositories; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.project_repositories (
    project_id uuid NOT NULL,
    host text NOT NULL,
    repository_id bigint NOT NULL,
    name text DEFAULT ''::text NOT NULL,
    installation_id bigint,
    unreachable_at timestamp with time zone,
    added_at timestamp with time zone DEFAULT now() NOT NULL,
    host_id uuid GENERATED ALWAYS AS (
CASE
    WHEN ((installation_id IS NULL) AND (host ~ '^[0-9a-f]{8}-[0-9a-f]{4}-'::text)) THEN (host)::uuid
    ELSE NULL::uuid
END) STORED,
    link_pull_requests boolean DEFAULT false NOT NULL,
    link_issues boolean DEFAULT false NOT NULL,
    link_branches boolean DEFAULT false NOT NULL,
    link_commits boolean DEFAULT false NOT NULL,
    CONSTRAINT project_repositories_installation_id_check CHECK ((installation_id > 0)),
    CONSTRAINT project_repositories_reach_check CHECK (((host ~ '^[0-9a-f]{8}-[0-9a-f]{4}-'::text) AND ((installation_id IS NOT NULL) OR (unreachable_at IS NULL)))),
    CONSTRAINT project_repositories_repository_id_check CHECK ((repository_id > 0))
);


ALTER TABLE public.project_repositories OWNER TO postgres;

--
-- Name: project_states; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.project_states (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    name text NOT NULL,
    state_group text NOT NULL,
    "position" integer NOT NULL,
    aliases text[] NOT NULL,
    icon text DEFAULT 'circle'::text NOT NULL,
    color text DEFAULT '#64748b'::text NOT NULL,
    CONSTRAINT project_states_state_group_check CHECK ((state_group = ANY (ARRAY['backlog'::text, 'unstarted'::text, 'started'::text, 'completed'::text, 'cancelled'::text])))
);


ALTER TABLE public.project_states OWNER TO postgres;

--
-- Name: projects; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.projects (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    key text NOT NULL,
    name text NOT NULL,
    blocked_rule text DEFAULT 'warn'::text NOT NULL,
    archived_at timestamp with time zone,
    description text DEFAULT ''::text NOT NULL,
    CONSTRAINT projects_blocked_rule_check CHECK ((blocked_rule = ANY (ARRAY['inform'::text, 'warn'::text, 'strict'::text])))
);


ALTER TABLE public.projects OWNER TO postgres;

--
-- Name: push_devices; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.push_devices (
    person_id uuid NOT NULL,
    endpoint_hash bytea NOT NULL,
    subscription bytea NOT NULL,
    grant_id uuid NOT NULL
);


ALTER TABLE public.push_devices OWNER TO postgres;

--
-- Name: quiet_hours; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.quiet_hours (
    person_id uuid NOT NULL,
    enabled boolean DEFAULT false NOT NULL,
    days integer[] DEFAULT '{0,1,2,3,4,5,6}'::integer[] NOT NULL,
    start_time time without time zone DEFAULT '22:00:00'::time without time zone NOT NULL,
    end_time time without time zone DEFAULT '08:00:00'::time without time zone NOT NULL,
    urgent_through boolean DEFAULT true NOT NULL,
    snoozed_until timestamp with time zone,
    CONSTRAINT quiet_hours_days_check CHECK ((days <@ '{0,1,2,3,4,5,6}'::integer[]))
);


ALTER TABLE public.quiet_hours OWNER TO postgres;

--
-- Name: reminder_runs; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.reminder_runs (
    id bigint NOT NULL,
    reminder_id uuid NOT NULL,
    person_id uuid NOT NULL,
    due_at timestamp with time zone NOT NULL,
    status text DEFAULT 'running'::text NOT NULL,
    reason text DEFAULT ''::text NOT NULL,
    body text DEFAULT ''::text NOT NULL,
    message_id bigint,
    request_id bigint,
    read_at timestamp with time zone,
    deliver_at timestamp with time zone,
    pending text[] DEFAULT '{}'::text[] NOT NULL,
    attempts integer DEFAULT 0 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    retry_at timestamp with time zone
);


ALTER TABLE public.reminder_runs OWNER TO postgres;

--
-- Name: reminder_runs_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

ALTER TABLE public.reminder_runs ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.reminder_runs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: reminders; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.reminders (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    person_id uuid NOT NULL,
    kind text NOT NULL,
    title text NOT NULL,
    body text DEFAULT ''::text NOT NULL,
    projects uuid[] DEFAULT '{}'::uuid[] NOT NULL,
    schedule jsonb NOT NULL,
    time_zone text DEFAULT ''::text NOT NULL,
    ends_on date,
    channels text[] DEFAULT '{}'::text[] NOT NULL,
    paused boolean DEFAULT false NOT NULL,
    failures integer DEFAULT 0 NOT NULL,
    next_at timestamp with time zone,
    session_id uuid,
    created_via text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    places jsonb DEFAULT '{}'::jsonb NOT NULL,
    item_id uuid,
    CONSTRAINT reminders_body_check CHECK ((length(body) <= 8000)),
    CONSTRAINT reminders_places_check CHECK ((jsonb_typeof(places) = 'object'::text)),
    CONSTRAINT reminders_schedule_check CHECK (((jsonb_typeof(schedule) = 'object'::text) AND ((schedule ->> 'kind'::text) = ANY (ARRAY['once'::text, 'day'::text, 'week'::text, 'month'::text])))),
    CONSTRAINT reminders_title_check CHECK ((length(title) <= 120))
);


ALTER TABLE public.reminders OWNER TO postgres;

--
-- Name: role_permissions; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.role_permissions (
    kind text NOT NULL,
    role text NOT NULL,
    permission text NOT NULL,
    CONSTRAINT role_permissions_check CHECK (((permission = '*'::text) = ((kind = 'instance'::text) AND (role = 'root'::text))))
);


ALTER TABLE public.role_permissions OWNER TO postgres;

--
-- Name: roles; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.roles (
    kind text NOT NULL,
    id text NOT NULL,
    name text NOT NULL,
    about text DEFAULT ''::text NOT NULL,
    fixed boolean DEFAULT false NOT NULL,
    "position" integer DEFAULT 100 NOT NULL,
    CONSTRAINT roles_about_check CHECK ((length(about) <= 200)),
    CONSTRAINT roles_kind_check CHECK ((kind = ANY (ARRAY['instance'::text, 'project'::text, 'machine'::text]))),
    CONSTRAINT roles_name_check CHECK (((length(name) >= 1) AND (length(name) <= 60)))
);


ALTER TABLE public.roles OWNER TO postgres;

--
-- Name: saved_view_choices; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.saved_view_choices (
    project_id uuid NOT NULL,
    person_id uuid NOT NULL,
    view_id uuid NOT NULL
);


ALTER TABLE public.saved_view_choices OWNER TO postgres;

--
-- Name: saved_views; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.saved_views (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    owner_id uuid,
    name text NOT NULL,
    layout text NOT NULL,
    search text NOT NULL,
    priority text NOT NULL,
    only_mine boolean NOT NULL,
    display jsonb DEFAULT '{}'::jsonb NOT NULL,
    icon text DEFAULT 'layers'::text NOT NULL,
    "position" integer DEFAULT 0 NOT NULL,
    visibility text DEFAULT 'private'::text NOT NULL,
    project_default boolean DEFAULT false NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    slug text NOT NULL,
    CONSTRAINT saved_views_default_unowned CHECK (((NOT project_default) OR (owner_id IS NULL))),
    CONSTRAINT saved_views_layout_check CHECK ((layout = ANY (ARRAY['board'::text, 'list'::text, 'table'::text, 'calendar'::text, 'timeline'::text]))),
    CONSTRAINT saved_views_owned CHECK ((project_default OR (owner_id IS NOT NULL)))
);


ALTER TABLE public.saved_views OWNER TO postgres;

--
-- Name: schema_detached; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.schema_detached (
    owner text NOT NULL,
    kind text NOT NULL,
    name text NOT NULL,
    on_table text NOT NULL,
    definition text NOT NULL
);


ALTER TABLE public.schema_detached OWNER TO postgres;

--
-- Name: schema_history; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.schema_history (
    seq bigint NOT NULL,
    owner text NOT NULL,
    number integer NOT NULL,
    name text NOT NULL,
    checksum text NOT NULL,
    down text NOT NULL,
    applied_at timestamp with time zone DEFAULT now() NOT NULL
);


ALTER TABLE public.schema_history OWNER TO postgres;

--
-- Name: schema_history_seq_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

ALTER TABLE public.schema_history ALTER COLUMN seq ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.schema_history_seq_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: seen_changes; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.seen_changes (
    person_id uuid NOT NULL,
    activity_id bigint NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


ALTER TABLE public.seen_changes OWNER TO postgres;

--
-- Name: sign_in_attempts; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.sign_in_attempts (
    key text NOT NULL,
    count integer NOT NULL,
    until timestamp with time zone NOT NULL
);


ALTER TABLE public.sign_in_attempts OWNER TO postgres;

--
-- Name: sign_in_identities; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.sign_in_identities (
    issuer text NOT NULL,
    subject text NOT NULL,
    person_id uuid NOT NULL,
    account text DEFAULT ''::text NOT NULL
);


ALTER TABLE public.sign_in_identities OWNER TO postgres;

--
-- Name: sign_in_pauses; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.sign_in_pauses (
    id bigint NOT NULL,
    kind text NOT NULL,
    person_id uuid,
    provider_id uuid,
    data jsonb DEFAULT '{}'::jsonb NOT NULL,
    paused_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT sign_in_pauses_kind_check CHECK ((kind = ANY (ARRAY['provider'::text, 'passkey'::text, 'two_step'::text, 'rules'::text])))
);


ALTER TABLE public.sign_in_pauses OWNER TO postgres;

--
-- Name: sign_in_pauses_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

ALTER TABLE public.sign_in_pauses ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.sign_in_pauses_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: sign_in_providers; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.sign_in_providers (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    kind text DEFAULT 'oidc'::text NOT NULL,
    name text NOT NULL,
    issuer text NOT NULL,
    client_id text NOT NULL,
    sealed_secret bytea,
    scopes text DEFAULT 'openid profile email'::text NOT NULL,
    roles_path text DEFAULT ''::text NOT NULL,
    enabled boolean DEFAULT false NOT NULL,
    create_people boolean DEFAULT false NOT NULL,
    only_from text DEFAULT ''::text NOT NULL,
    sync_roles boolean DEFAULT true NOT NULL,
    sync_name boolean DEFAULT false NOT NULL,
    required_roles text[] DEFAULT '{}'::text[] NOT NULL,
    sign_out_there boolean DEFAULT false NOT NULL,
    follow_session boolean DEFAULT false NOT NULL,
    CONSTRAINT sign_in_providers_name_check CHECK (((length(name) >= 1) AND (length(name) <= 60)))
);


ALTER TABLE public.sign_in_providers OWNER TO postgres;

--
-- Name: sign_in_roles; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.sign_in_roles (
    provider_id uuid NOT NULL,
    value text NOT NULL,
    role text NOT NULL,
    "position" integer DEFAULT 0 NOT NULL,
    role_kind text GENERATED ALWAYS AS ('instance'::text) STORED NOT NULL,
    CONSTRAINT sign_in_roles_no_root CHECK ((role <> 'root'::text))
);


ALTER TABLE public.sign_in_roles OWNER TO postgres;

--
-- Name: sign_in_steps; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.sign_in_steps (
    token_hash bytea NOT NULL,
    person_id uuid NOT NULL,
    expires_at timestamp with time zone DEFAULT (now() + '00:10:00'::interval) NOT NULL
);


ALTER TABLE public.sign_in_steps OWNER TO postgres;

--
-- Name: slack_account_challenges; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.slack_account_challenges (
    one boolean DEFAULT true NOT NULL,
    person_id uuid NOT NULL,
    team_id text NOT NULL,
    slack_user_id text NOT NULL,
    code_hash bytea NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    requested_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT slack_account_challenges_one_check CHECK (one)
);


ALTER TABLE public.slack_account_challenges OWNER TO postgres;

--
-- Name: slack_account_links; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.slack_account_links (
    one boolean DEFAULT true NOT NULL,
    person_id uuid NOT NULL,
    team_id text NOT NULL,
    slack_user_id text NOT NULL,
    notify boolean DEFAULT true NOT NULL,
    CONSTRAINT slack_account_links_one_check CHECK (one)
);


ALTER TABLE public.slack_account_links OWNER TO postgres;

--
-- Name: slack_app_configurations; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.slack_app_configurations (
    one boolean DEFAULT true NOT NULL,
    sealed_access_token bytea NOT NULL,
    sealed_refresh_token bytea NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    CONSTRAINT slack_app_configurations_one_check CHECK (one)
);


ALTER TABLE public.slack_app_configurations OWNER TO postgres;

--
-- Name: slack_app_names; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.slack_app_names (
    one boolean DEFAULT true NOT NULL,
    name text NOT NULL,
    command text,
    applied_command text,
    icon bytea,
    CONSTRAINT slack_app_names_one_check CHECK (one)
);


ALTER TABLE public.slack_app_names OWNER TO postgres;

--
-- Name: slack_comment_messages; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.slack_comment_messages (
    comment_id bigint NOT NULL,
    one boolean DEFAULT true NOT NULL,
    team_id text NOT NULL,
    channel_id text NOT NULL,
    message_ts text NOT NULL,
    thread_ts text NOT NULL,
    CONSTRAINT slack_comment_messages_one_check CHECK (one)
);


ALTER TABLE public.slack_comment_messages OWNER TO postgres;

--
-- Name: slack_files; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.slack_files (
    id bigint NOT NULL,
    one boolean DEFAULT true NOT NULL,
    item_id uuid NOT NULL,
    comment_id bigint,
    actor_id uuid NOT NULL,
    file_id text NOT NULL,
    attempts integer DEFAULT 0 NOT NULL,
    due_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT slack_files_file_id_check CHECK ((file_id ~ '^F[A-Z0-9]{3,31}$'::text)),
    CONSTRAINT slack_files_one_check CHECK (one)
);


ALTER TABLE public.slack_files OWNER TO postgres;

--
-- Name: slack_files_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

ALTER TABLE public.slack_files ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.slack_files_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: slack_install_states; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.slack_install_states (
    person_id uuid NOT NULL,
    config_id uuid NOT NULL,
    state_hash bytea NOT NULL,
    expires_at timestamp with time zone NOT NULL
);


ALTER TABLE public.slack_install_states OWNER TO postgres;

--
-- Name: slack_item_action_receipts; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.slack_item_action_receipts (
    one boolean DEFAULT true NOT NULL,
    team_id text NOT NULL,
    view_id text NOT NULL,
    CONSTRAINT slack_item_action_receipts_one_check CHECK (one)
);


ALTER TABLE public.slack_item_action_receipts OWNER TO postgres;

--
-- Name: slack_item_messages; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.slack_item_messages (
    person_id uuid NOT NULL,
    item_id uuid NOT NULL,
    slack_user_id text NOT NULL,
    channel text NOT NULL,
    ts text NOT NULL,
    posted_at timestamp with time zone DEFAULT now() NOT NULL,
    activity_ids bigint[] DEFAULT '{}'::bigint[] NOT NULL
);


ALTER TABLE public.slack_item_messages OWNER TO postgres;

--
-- Name: slack_pending_apps; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.slack_pending_apps (
    one boolean DEFAULT true NOT NULL,
    config_id uuid DEFAULT gen_random_uuid() NOT NULL,
    app_id text NOT NULL,
    client_id text NOT NULL,
    sealed_client_secret bytea NOT NULL,
    sealed_signing_secret bytea NOT NULL,
    team_id text,
    team_name text,
    bot_id text,
    sealed_token bytea,
    CONSTRAINT slack_pending_apps_one_check CHECK (one)
);


ALTER TABLE public.slack_pending_apps OWNER TO postgres;

--
-- Name: slack_sign_in_configs; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.slack_sign_in_configs (
    one boolean DEFAULT true NOT NULL,
    config_id uuid DEFAULT gen_random_uuid() NOT NULL,
    team_id text NOT NULL,
    client_id text NOT NULL,
    sealed_client_secret bytea NOT NULL,
    CONSTRAINT slack_sign_in_configs_one_check CHECK (one)
);


ALTER TABLE public.slack_sign_in_configs OWNER TO postgres;

--
-- Name: slack_sign_in_states; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.slack_sign_in_states (
    one boolean DEFAULT true NOT NULL,
    person_id uuid NOT NULL,
    config_id uuid NOT NULL,
    team_id text NOT NULL,
    state_hash bytea NOT NULL,
    nonce text NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    expected_slack_user_id text DEFAULT ''::text NOT NULL,
    CONSTRAINT slack_sign_in_states_one_check CHECK (one)
);


ALTER TABLE public.slack_sign_in_states OWNER TO postgres;

--
-- Name: slack_workspace_connections; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.slack_workspace_connections (
    one boolean DEFAULT true NOT NULL,
    team_id text NOT NULL,
    team_name text NOT NULL,
    bot_id text NOT NULL,
    sealed_token bytea,
    verified_at timestamp with time zone DEFAULT now() NOT NULL,
    sealed_signing_secret bytea,
    disconnected_at timestamp with time zone,
    CONSTRAINT slack_workspace_connections_one_check CHECK (one),
    CONSTRAINT slack_workspace_connections_token_check CHECK (((sealed_token IS NULL) = (disconnected_at IS NOT NULL)))
);


ALTER TABLE public.slack_workspace_connections OWNER TO postgres;

--
-- Name: two_step_challenges; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.two_step_challenges (
    person_id uuid NOT NULL,
    kind text NOT NULL,
    data bytea NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    expires_at timestamp with time zone DEFAULT (now() + '00:10:00'::interval) NOT NULL,
    CONSTRAINT two_step_challenges_kind_check CHECK ((kind = ANY (ARRAY['email'::text, 'passkey-use'::text, 'passkey-add'::text])))
);


ALTER TABLE public.two_step_challenges OWNER TO postgres;

--
-- Name: two_steps; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.two_steps (
    person_id uuid NOT NULL,
    sealed_secret bytea,
    confirmed boolean DEFAULT false NOT NULL,
    last_step bigint DEFAULT 0 NOT NULL,
    recovery bytea[] DEFAULT '{}'::bytea[] NOT NULL,
    email boolean DEFAULT false NOT NULL,
    prefer text DEFAULT ''::text NOT NULL,
    CONSTRAINT two_steps_app CHECK (((NOT confirmed) OR (sealed_secret IS NOT NULL))),
    CONSTRAINT two_steps_prefer_check CHECK ((prefer = ANY (ARRAY[''::text, 'app'::text, 'passkey'::text, 'email'::text])))
);


ALTER TABLE public.two_steps OWNER TO postgres;

--
-- Name: webhook_deliveries; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.webhook_deliveries (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    webhook_id uuid NOT NULL,
    activity_id bigint,
    event text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    due_at timestamp with time zone DEFAULT now(),
    attempts integer DEFAULT 0 NOT NULL,
    status integer DEFAULT 0 NOT NULL,
    problem text DEFAULT ''::text NOT NULL,
    sent_at timestamp with time zone
);


ALTER TABLE public.webhook_deliveries OWNER TO postgres;

--
-- Name: webhook_projects; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.webhook_projects (
    webhook_id uuid NOT NULL,
    project_id uuid NOT NULL
);


ALTER TABLE public.webhook_projects OWNER TO postgres;

--
-- Name: wiki_draft_people; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.wiki_draft_people (
    draft uuid NOT NULL,
    client bigint NOT NULL,
    person_id uuid NOT NULL,
    place text DEFAULT ''::text NOT NULL,
    seen_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT wiki_draft_people_place_check CHECK ((length(place) <= 2000))
);


ALTER TABLE public.wiki_draft_people OWNER TO postgres;

--
-- Name: wiki_draft_steps; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.wiki_draft_steps (
    id bigint NOT NULL,
    draft uuid NOT NULL,
    data bytea NOT NULL
);


ALTER TABLE public.wiki_draft_steps OWNER TO postgres;

--
-- Name: wiki_draft_steps_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

ALTER TABLE public.wiki_draft_steps ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.wiki_draft_steps_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: wiki_drafts; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.wiki_drafts (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    page_id uuid NOT NULL,
    revision integer NOT NULL,
    published bigint DEFAULT 0 NOT NULL
);


ALTER TABLE public.wiki_drafts OWNER TO postgres;

--
-- Name: wiki_files; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.wiki_files (
    id uuid NOT NULL,
    page_id uuid,
    uploaded_by uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    version_of uuid NOT NULL,
    version integer DEFAULT 1 NOT NULL,
    CONSTRAINT wiki_files_version_check CHECK ((version > 0))
);


ALTER TABLE public.wiki_files OWNER TO postgres;

--
-- Name: wiki_pages; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.wiki_pages (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    parent_id uuid,
    title text NOT NULL,
    body text DEFAULT ''::text NOT NULL,
    revision integer DEFAULT 1 NOT NULL,
    updated_by uuid NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    deleted_by uuid,
    private_to uuid,
    created_by uuid NOT NULL,
    doc tsvector GENERATED ALWAYS AS ((setweight(to_tsvector('english'::regconfig, title), 'A'::"char") || to_tsvector('english'::regconfig, body))) STORED,
    CONSTRAINT wiki_pages_body_check CHECK ((length(body) <= 500000)),
    CONSTRAINT wiki_pages_title_check CHECK (((length(TRIM(BOTH FROM title)) >= 1) AND (length(TRIM(BOTH FROM title)) <= 200)))
);


ALTER TABLE public.wiki_pages OWNER TO postgres;

--
-- Name: wiki_versions; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.wiki_versions (
    page_id uuid NOT NULL,
    revision integer NOT NULL,
    title text NOT NULL,
    body text NOT NULL,
    edited_by uuid NOT NULL,
    edited_at timestamp with time zone NOT NULL,
    private_to uuid
);


ALTER TABLE public.wiki_versions OWNER TO postgres;

--
-- Name: work_items; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.work_items (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    number bigint NOT NULL,
    title text NOT NULL,
    state_id uuid NOT NULL,
    created_by uuid NOT NULL,
    completed_at timestamp with time zone,
    module_id uuid,
    cycle_id uuid,
    description text DEFAULT ''::text NOT NULL,
    priority text DEFAULT 'none'::text NOT NULL,
    snoozed_until timestamp with time zone,
    start_date date,
    due_date date,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    archived_at timestamp with time zone,
    rank numeric NOT NULL,
    blocked boolean DEFAULT false NOT NULL,
    closed_at timestamp with time zone,
    CONSTRAINT work_item_dates CHECK ((start_date <= due_date)),
    CONSTRAINT work_items_priority_check CHECK ((priority = ANY (ARRAY['urgent'::text, 'high'::text, 'medium'::text, 'low'::text, 'none'::text]))),
    CONSTRAINT work_items_title_check CHECK (((length(title) >= 1) AND (length(title) <= 250)))
);


ALTER TABLE public.work_items OWNER TO postgres;

--
-- Name: workflow_label_defaults; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.workflow_label_defaults (
    default_key text NOT NULL,
    name text NOT NULL,
    color text NOT NULL,
    icon text NOT NULL,
    "position" integer NOT NULL
);


ALTER TABLE public.workflow_label_defaults OWNER TO postgres;

--
-- Name: workspace_logos; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.workspace_logos (
    name text NOT NULL,
    image bytea NOT NULL,
    type text NOT NULL,
    uploaded_at timestamp with time zone DEFAULT now() NOT NULL
);


ALTER TABLE public.workspace_logos OWNER TO postgres;

--
-- Data for Name: account_keys; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.account_keys (id, person_id, secret_hash, created_by, created_at, expires_at, last_used_at) FROM stdin;
\.


--
-- Data for Name: admin_notices; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.admin_notices (id, kind, title, body, link, created_at, dismissed_at) FROM stdin;
\.


--
-- Data for Name: ai_account_models; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.ai_account_models (account_id, model_id) FROM stdin;
\.


--
-- Data for Name: ai_accounts; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.ai_accounts (id, provider, name, sealed_key, key_hint, all_models, enabled, "position", failed_at, failure, created_at) FROM stdin;
\.


--
-- Data for Name: ai_models; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.ai_models (id, provider, model, name, context_window, max_input_tokens, max_output_tokens, effort_levels, tools, vision, input_price, output_price, cache_read_price, cache_write_price, price_tiers, enabled, origin, updated_at, builtin_tools, compact_at) FROM stdin;
\.


--
-- Data for Name: ai_usage; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.ai_usage (id, provider, model, ai_account_id, effort, status, failure, input_tokens, output_tokens, cache_read_tokens, cache_write_tokens, input_price, output_price, cache_read_price, cache_write_price, cost, duration_ms, created_at, failure_detail, tool_calls, tool_cost) FROM stdin;
\.


--
-- Data for Name: background_work; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.background_work (name, ran_at, ok_at, failures, doing, error, error_at) FROM stdin;
\.


--
-- Data for Name: backup_runs; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.backup_runs (kind, started_at, finished_at, ok_at, error, detail, requested_at, notified_at) FROM stdin;
database	\N	\N	\N			\N	\N
files	\N	\N	\N			\N	\N
\.


--
-- Data for Name: backup_settings; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.backup_settings (one, database_on, database_every_hours, keep_by, keep_days, keep_count, files_on, files_every_hours, files_same_storage, changed_at) FROM stdin;
t	f	12	days	14	14	f	12	t	2026-12-30 14:55:50.284698+00
\.


--
-- Data for Name: backup_storages; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.backup_storages (purpose, endpoint, bucket, region, prefix, addressing, access_key, sealed_secret) FROM stdin;
\.


--
-- Data for Name: bots; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.bots (id, key, connection, person_id, enabled, retired_at) FROM stdin;
00000000-0000-4000-8000-000000000001	pilot	\N	00000000-0000-4000-8000-000000000001	t	\N
\.


--
-- Data for Name: browser_notification_windows; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.browser_notification_windows (person_id, next_at) FROM stdin;
\.


--
-- Data for Name: calendar_links; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.calendar_links (person_id, token_hash, created_at, used_at) FROM stdin;
\.


--
-- Data for Name: code_host_accounts; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.code_host_accounts (host_id, person_id, login, sealed_token) FROM stdin;
\.


--
-- Data for Name: code_host_apps; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.code_host_apps (kind, name, installation_id, address) FROM stdin;
\.


--
-- Data for Name: code_host_deliveries; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.code_host_deliveries (host_id, delivery, received_at) FROM stdin;
\.


--
-- Data for Name: code_host_logins; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.code_host_logins (site, person_id, login) FROM stdin;
\.


--
-- Data for Name: code_host_objects; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.code_host_objects (id, host, repository_id, kind, ref, title, state, source_updated_at) FROM stdin;
\.


--
-- Data for Name: code_host_repositories; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.code_host_repositories (host_id, repository_id, name, hook_id, last_event, last_event_at) FROM stdin;
\.


--
-- Data for Name: code_hosts; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.code_hosts (id, kind, name, address, login, sealed_token, sealed_secret, last_rejected_at, app) FROM stdin;
\.


--
-- Data for Name: comment_reactions; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.comment_reactions (comment_id, person_id, emoji, via, created_at) FROM stdin;
\.


--
-- Data for Name: cycles; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.cycles (id, project_id, name, starts_on, ends_on) FROM stdin;
\.


--
-- Data for Name: delivery_settings; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.delivery_settings (one, contact, public_key, sealed_key) FROM stdin;
\.


--
-- Data for Name: discarded_files; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.discarded_files (id, due_at) FROM stdin;
\.


--
-- Data for Name: external_conversation_objects; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.external_conversation_objects (id, provider, channel, thread, message) FROM stdin;
\.


--
-- Data for Name: external_conversation_posts; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.external_conversation_posts (item_id, object_id, activity_id, shared_by, due_at, attempts, sent_at) FROM stdin;
\.


--
-- Data for Name: files; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.files (id, file_name, size_bytes, media_type, sha256, modified_ms, uploaded_by, created_at) FROM stdin;
\.


--
-- Data for Name: github_account_states; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.github_account_states (one, person_id, state_hash, sealed_verifier, expires_at) FROM stdin;
\.


--
-- Data for Name: github_accounts; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.github_accounts (one, person_id, github_user_id, login, sealed_token, expires_at) FROM stdin;
\.


--
-- Data for Name: github_app_registration_states; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.github_app_registration_states (one, actor_id, state_hash, organization, expires_at, replace_app_id, address) FROM stdin;
\.


--
-- Data for Name: github_deliveries; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.github_deliveries (id, installation_id, event, received_at) FROM stdin;
\.


--
-- Data for Name: github_installation_deliveries; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.github_installation_deliveries (one, id) FROM stdin;
\.


--
-- Data for Name: github_observed_repositories; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.github_observed_repositories (installation_id, repository_id) FROM stdin;
\.


--
-- Data for Name: github_registered_apps; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.github_registered_apps (one, app_id, slug, owner_id, owner_login, owner_type, sealed_credentials, approved_permissions, active_installation_id, address) FROM stdin;
\.


--
-- Data for Name: github_settings; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.github_settings (one, installation_id, sealed_secret, revision, last_ping_at, last_rejected_at, last_rejection) FROM stdin;
\.


--
-- Data for Name: imported_comments; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.imported_comments (item_id, source_id, comment_id) FROM stdin;
\.


--
-- Data for Name: imported_items; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.imported_items (project_id, source, site, source_key, item_id) FROM stdin;
\.


--
-- Data for Name: inbox_entries; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.inbox_entries (activity_id, recipient_id, read_at, first_activity_id, alerted, shown_at, reaction, reacted_by, reacted_at) FROM stdin;
\.


--
-- Data for Name: inbox_queue; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.inbox_queue (recipient_id, activity_id, first_activity_id, started_at, ready_at) FROM stdin;
\.


--
-- Data for Name: instance_history; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.instance_history (id, created_at, actor, action, detail, actor_id, subject_id) FROM stdin;
\.


--
-- Data for Name: instance_settings; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.instance_settings (one, password_login, setup_code, two_step_required, email_failure, email_failed_at, root_two_step, step_app, step_passkey, step_email, mcp, own_apps, calendar_links, name, setup_open_until, onboarding, secret_key_fingerprint, email_settings, sealed_email_secrets) FROM stdin;
t	t	\N	f		\N	f	t	f	f	t	t	t		\N	done		{}	\N
\.


--
-- Data for Name: integration_errors; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.integration_errors (integration, doing, message, created_at) FROM stdin;
\.


--
-- Data for Name: item_activities; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.item_activities (id, item_id, actor_id, field, old_value, new_value, created_at, via, mentions, on_behalf_of, comment_id, code_object_id) FROM stdin;
\.


--
-- Data for Name: item_assignees; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.item_assignees (item_id, person_id) FROM stdin;
\.


--
-- Data for Name: item_attachments; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.item_attachments (id, item_id, uploaded_by, created_at, comment_id, draft, deleted_at) FROM stdin;
\.


--
-- Data for Name: item_code_links; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.item_code_links (item_id, object_id, source, dismissed, created_at) FROM stdin;
\.


--
-- Data for Name: item_comments; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.item_comments (id, item_id, author_id, body, reply_to, answers, via, mentions, on_behalf_of, created_at, edited_at, deleted_at, deleted_by) FROM stdin;
\.


--
-- Data for Name: item_external_conversation_links; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.item_external_conversation_links (item_id, object_id, linked_by, linked_at, updates_by) FROM stdin;
\.


--
-- Data for Name: item_field_values; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.item_field_values (project_id, item_id, field_id, value) FROM stdin;
\.


--
-- Data for Name: item_former_keys; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.item_former_keys (project_id, number, item_id) FROM stdin;
\.


--
-- Data for Name: item_imports; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.item_imports (id, project_id, started_by, source, label, phase, found, done, created, updated, statuses, mapping, people_missing, skipped, columns, error, stop_asked, started_at, alive_at, finished_at, inputs) FROM stdin;
\.


--
-- Data for Name: item_labels; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.item_labels (project_id, item_id, label_id) FROM stdin;
\.


--
-- Data for Name: item_links; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.item_links (id, item_id, title, url, added_by, created_at) FROM stdin;
\.


--
-- Data for Name: item_merge_rules; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.item_merge_rules (item_id, set_by) FROM stdin;
\.


--
-- Data for Name: item_relations; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.item_relations (id, project_id, source_id, target_id, kind, duplicate_item_id, target_project_id) FROM stdin;
\.


--
-- Data for Name: item_reminders; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.item_reminders (item_id, kind, due_on, person_id) FROM stdin;
\.


--
-- Data for Name: item_templates; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.item_templates (id, project_id, name, title, priority, description, label_ids) FROM stdin;
\.


--
-- Data for Name: item_text_version_files; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.item_text_version_files (version_id, file_id, placement) FROM stdin;
\.


--
-- Data for Name: item_text_versions; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.item_text_versions (id, item_id, comment_id, version, body, edited_by, edited_at) FROM stdin;
\.


--
-- Data for Name: item_watchers; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.item_watchers (item_id, person_id, watching) FROM stdin;
\.


--
-- Data for Name: labels; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.labels (id, project_id, name, color, "position", default_key, icon) FROM stdin;
\.


--
-- Data for Name: live_change_settings; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.live_change_settings (person_id, show_on_board, sound, sound_minutes) FROM stdin;
\.


--
-- Data for Name: missing_backup_files; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.missing_backup_files (key, gone_at) FROM stdin;
\.


--
-- Data for Name: missing_files; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.missing_files (id) FROM stdin;
\.


--
-- Data for Name: modules; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.modules (id, project_id, name) FROM stdin;
\.


--
-- Data for Name: notification_accounts; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.notification_accounts (person_id, provider) FROM stdin;
\.


--
-- Data for Name: notification_channel_settings; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.notification_channel_settings (id, person_id, provider, reminders) FROM stdin;
4	\N	web	f
3	\N	email	t
1	\N	inbox	t
5	\N	slack	t
\.


--
-- Data for Name: notification_channels; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.notification_channels (provider, enabled, hidden, keeps, needs_account, least_minutes, gather_seconds, bundle, digests, ready) FROM stdin;
web	t	f	f	f	0	10	all	{}	t
email	t	f	f	f	15	0	all	{every_day,every_week,every_month}	t
inbox	t	f	t	f	0	0		{}	t
slack	t	f	f	t	0	30	item	{}	t
\.


--
-- Data for Name: notification_deliveries; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.notification_deliveries (person_id, activity_id, due_at, attempts, provider, batch_started, minutes, schedule, day, at) FROM stdin;
\.


--
-- Data for Name: notification_queue; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.notification_queue (id, activity_id, recipients) FROM stdin;
\.


--
-- Data for Name: notification_rules; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.notification_rules (place_id, "position", minutes, events, priorities, relations, projects, scope, enabled, schedule, day, at) FROM stdin;
1	0	0	{assignee,assignment,comment,"due date","mention unwatched","mention watched",due_reminder,overdue_reminder,state,unblocked,reply,reaction,other}	{}	{}	{}	all	t	every_minute	\N	\N
3	0	60	{"mention watched","mention unwatched",assignment,unblocked,comment,state,"due date",priority}	{}	{assigned}	{}	all	t	every_minute	\N	\N
3	1	15	{due_reminder,overdue_reminder}	{}	{}	{}	all	t	every_minute	\N	\N
4	0	0	{"mention watched",due_reminder,overdue_reminder,"due date"}	{}	{}	{}	all	t	every_minute	\N	\N
5	0	0	{assignment,comment,"mention unwatched","mention watched",due_reminder,overdue_reminder,state,unblocked,reply}	{}	{}	{}	all	t	every_minute	\N	\N
\.


--
-- Data for Name: oauth_apps; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.oauth_apps (id, kind, name, redirects, machine_id, ends_at, created_at, rights, owner_id) FROM stdin;
web	web	Web app	{}	\N	\N	2026-12-30 14:55:50.284698+00	{}	\N
\.


--
-- Data for Name: oauth_codes; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.oauth_codes (code_hash, app_id, person_id, redirect, challenge, used, grant_id, expires_at, only_mcp, rights) FROM stdin;
\.


--
-- Data for Name: oauth_grants; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.oauth_grants (id, app_id, person_id, created_at, idle_until, expires_at, proved_at, only_mcp, rights, provider_id, provider_session, sealed_id_token, sealed_refresh_token, provider_checked_at, device) FROM stdin;
\.


--
-- Data for Name: oauth_secrets; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.oauth_secrets (hash, app_id, created_at, expires_at) FROM stdin;
\.


--
-- Data for Name: oauth_tokens; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.oauth_tokens (token_hash, grant_id, refresh, replaced_at, expires_at) FROM stdin;
\.


--
-- Data for Name: passkeys; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.passkeys (id, person_id, name, credential_id, credential, created_at, used_at) FROM stdin;
\.


--
-- Data for Name: password_links; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.password_links (token_hash, person_id, expires_at, by_email, created_at) FROM stdin;
\.


--
-- Data for Name: pending_sign_in_links; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.pending_sign_in_links (token_hash, provider_id, person_id, issuer, subject, account, expires_at) FROM stdin;
\.


--
-- Data for Name: people; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.people (id, email, name, password_hash, active, username, machine, deleted_at, kind, password_allowed, time_zone, created_at, welcomed_at, pilot_memory) FROM stdin;
00000000-0000-4000-8000-000000000001	pilot@bot.invalid	Pilot	\N	t	\N	t	\N	bot	t		2026-12-30 14:55:50.284698+00	\N	t
00000000-0000-4000-8000-000000000002	imported@system.invalid	Imported	\N	t	\N	t	\N	system	t		2026-12-30 14:55:50.284698+00	\N	t
00000000-0000-4000-8000-000000000003	kam@system.invalid	kam	\N	t	\N	t	\N	system	t		2026-12-30 14:55:50.284698+00	\N	t
\.


--
-- Data for Name: person_roles; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.person_roles (person_id, role, provider_id, role_kind) FROM stdin;
\.


--
-- Data for Name: pilot_actions; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.pilot_actions (id, session_id, call_id, "position", project_id, item_id, input, status, activity, created_at, kind, request_id, needs, needs_approval, reason, result, failure, expires_at) FROM stdin;
\.


--
-- Data for Name: pilot_connection_access; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.pilot_connection_access (connection_id, role, person_id) FROM stdin;
\.


--
-- Data for Name: pilot_connection_accounts; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.pilot_connection_accounts (connection_id, person_id, sealed_token, created_at) FROM stdin;
\.


--
-- Data for Name: pilot_connection_projects; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.pilot_connection_projects (connection_id, project_id) FROM stdin;
\.


--
-- Data for Name: pilot_connection_states; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.pilot_connection_states (state_hash, connection_id, person_id, sealed, expires_at) FROM stdin;
\.


--
-- Data for Name: pilot_connection_tool_access; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.pilot_connection_tool_access (connection_id, tool, role) FROM stdin;
\.


--
-- Data for Name: pilot_connections; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.pilot_connections (id, name, url, sign_in, sealed_app, enabled, for_everyone, all_projects, tools, loaded_at, created_at, sealed_headers, own_form, scopes, authorize_url, token_url) FROM stdin;
\.


--
-- Data for Name: pilot_counts; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.pilot_counts (day, topic, name, count) FROM stdin;
\.


--
-- Data for Name: pilot_memories; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.pilot_memories (id, person_id, text, projects, item_id, surface, source, session_id, created_at, used_at) FROM stdin;
\.


--
-- Data for Name: pilot_messages; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.pilot_messages (id, session_id, role, content, ending, created_at, summary, source_hash, request_id, covers_id, origin, state, text, audience, refers_session_id, refers_until_id) FROM stdin;
\.


--
-- Data for Name: pilot_project_settings; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.pilot_project_settings (project_id, mode, read_files, read_code, read_source, in_comments) FROM stdin;
\.


--
-- Data for Name: pilot_ratings; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.pilot_ratings (id, message_id, good, reason, note, created_at) FROM stdin;
\.


--
-- Data for Name: pilot_replies; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.pilot_replies (question_id, answer_id, request_id) FROM stdin;
\.


--
-- Data for Name: pilot_request_calls; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.pilot_request_calls (usage_id, request_id) FROM stdin;
\.


--
-- Data for Name: pilot_requests; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.pilot_requests (id, person_id, project_id, session_id, status, created_at, ended_at, surface, kind, research, delivered, trigger, failure, model_list, sub, private_context, question_kind) FROM stdin;
\.


--
-- Data for Name: pilot_session_files; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.pilot_session_files (id, session_id) FROM stdin;
\.


--
-- Data for Name: pilot_session_projects; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.pilot_session_projects (session_id, project_id) FROM stdin;
\.


--
-- Data for Name: pilot_sessions; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.pilot_sessions (id, person_id, title, scope, item_id, created_at, used_at, read_only, page_id, research, working_until, working_on, surface, archived_at, seen_at, model_id, effort, context_tokens, context_estimated, web, place_key, place, parent_id) FROM stdin;
\.


--
-- Data for Name: pilot_settings; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.pilot_settings (one, enabled, web_mode, web_sites, chat_instructions, summary_instructions, archived_days, person_daily_allowance, person_monthly_allowance, team_monthly_allowance, session_gap_hours, waiting_messages, sessions_at_once, restart_resume_minutes, create_card_hours, card_hours, card_refresh_minutes, highest_mode, post_retry_minutes, sub_sessions, advisor_at_once, answer_minutes, collector_minutes, progress_minutes, memory, memory_limit, surfaces_off, nearby_exchanges, nearby_hours, helper_tokens, answer_lookups, sub_session_lookups, answer_tokens, sub_session_minutes) FROM stdin;
\.


--
-- Data for Name: pilot_task_models; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.pilot_task_models (task, model_id, effort, rank) FROM stdin;
\.


--
-- Data for Name: pilot_tool_calls; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.pilot_tool_calls (id, connection_id, connection_name, tool, tool_title, person_id, outcome, created_at) FROM stdin;
\.


--
-- Data for Name: project_counters; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.project_counters (project_id, last_number) FROM stdin;
\.


--
-- Data for Name: project_field_options; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.project_field_options (id, field_id, name, "position", archived) FROM stdin;
\.


--
-- Data for Name: project_fields; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.project_fields (id, project_id, name, kind, hint, "position", archived_at, created_at) FROM stdin;
\.


--
-- Data for Name: project_members; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.project_members (project_id, person_id, role) FROM stdin;
\.


--
-- Data for Name: project_repositories; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.project_repositories (project_id, host, repository_id, name, installation_id, unreachable_at, added_at, link_pull_requests, link_issues, link_branches, link_commits) FROM stdin;
\.


--
-- Data for Name: project_states; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.project_states (id, project_id, name, state_group, "position", aliases, icon, color) FROM stdin;
\.


--
-- Data for Name: projects; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.projects (id, key, name, blocked_rule, archived_at, description) FROM stdin;
\.


--
-- Data for Name: push_devices; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.push_devices (person_id, endpoint_hash, subscription, grant_id) FROM stdin;
\.


--
-- Data for Name: quiet_hours; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.quiet_hours (person_id, enabled, days, start_time, end_time, urgent_through, snoozed_until) FROM stdin;
\.


--
-- Data for Name: reminder_runs; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.reminder_runs (id, reminder_id, person_id, due_at, status, reason, body, message_id, request_id, read_at, deliver_at, pending, attempts, created_at, retry_at) FROM stdin;
\.


--
-- Data for Name: reminders; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.reminders (id, person_id, kind, title, body, projects, schedule, time_zone, ends_on, channels, paused, failures, next_at, session_id, created_via, created_at, updated_at, deleted_at, places, item_id) FROM stdin;
\.


--
-- Data for Name: role_permissions; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.role_permissions (kind, role, permission) FROM stdin;
instance	root	*
instance	admin	people.manage
instance	admin	roles.manage
instance	admin	apps.manage
instance	admin	integrations.manage
instance	admin	ai.manage
instance	admin	history.read
instance	admin	projects.create
instance	admin	wiki.read
instance	admin	wiki.write
instance	admin	wiki.manage
instance	admin	project.read
instance	admin	comments.write
instance	admin	items.write
instance	admin	project.manage
instance	admin	members.manage
instance	member	projects.create
instance	member	wiki.read
instance	member	wiki.write
instance	viewer	wiki.read
project	admin	project.read
project	admin	comments.write
project	admin	items.write
project	admin	project.manage
project	admin	members.manage
project	member	project.read
project	member	comments.write
project	member	items.write
project	viewer	project.read
instance	admin	mcp.use
instance	member	mcp.use
instance	admin	apps.create
instance	admin	repositories.manage
project	admin	repositories.manage
project	bot	project.read
project	bot	comments.write
project	bot	items.write
instance	admin	reminders.read
instance	admin	reminders.write
instance	member	reminders.read
instance	member	reminders.write
instance	admin	memories.read
instance	admin	memories.write
instance	member	memories.read
instance	member	memories.write
instance	admin	pilot.use
instance	member	pilot.use
instance	viewer	pilot.use
instance	admin	pilot.manage
\.


--
-- Data for Name: roles; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.roles (kind, id, name, about, fixed, "position") FROM stdin;
instance	root	Root	Everything, including sign-in methods and rules	t	0
instance	admin	Admin	People, settings and every project	f	1
instance	member	Member	The wiki, Pilot, and projects they are added to	f	2
instance	viewer	Viewer	Reads the wiki, and projects they are added to	f	3
project	admin	Project admin	Everything in the project	t	0
project	member	Member	Works on items and plans	f	1
project	viewer	Viewer	Only reads	f	2
project	bot	Bot	Reads, comments and changes items, for a bot	t	3
\.


--
-- Data for Name: saved_view_choices; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.saved_view_choices (project_id, person_id, view_id) FROM stdin;
\.


--
-- Data for Name: saved_views; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.saved_views (id, project_id, owner_id, name, layout, search, priority, only_mine, display, icon, "position", visibility, project_default, updated_at, slug) FROM stdin;
\.


--
-- Data for Name: schema_detached; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.schema_detached (owner, kind, name, on_table, definition) FROM stdin;
\.


--
-- Data for Name: schema_history; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.schema_history (seq, owner, number, name, checksum, down, applied_at) FROM stdin;
26	core	22	0022_reminders_tables.sql	0fc01f77a1b897622c760558a4d56281201e72daee59e5273414238cd1d49dd8	ALTER TABLE notification_channel_settings DROP COLUMN reminders;\nDROP TABLE reminder_runs,\n reminders;\n	2026-12-30 14:55:50.284698+00
33	core	28	0028_accounts_welcomed.sql	3c82ff842975f057922c354a080d0011ed2a110c6e010873ccc869e625e6f778	ALTER TABLE people DROP COLUMN welcomed_at;\n	2026-12-30 14:55:50.284698+00
42	core	37	0037_pilot_post_retry.sql	7d4755939cfafb3c4208eb6c7880fdfe84467f26f3f4645665c6a19067a5d5ea	ALTER TABLE pilot_settings DROP COLUMN post_retry_minutes;\n	2026-12-30 14:55:50.284698+00
49	core	44	0044_pilot_private_context.sql	d48125225fca6f001fc4334a86151c0f4bcf8a0f8a53d29cc8ec656e3e6a8a56	ALTER TABLE pilot_requests DROP COLUMN private_context;\n	2026-12-30 14:55:50.284698+00
60	core	53	0053_notification_channel_ready.sql	c2c03c51b47d6fc4f952c9da6b0334c1ae22777e335ecb925c302f0afe66c265	ALTER TABLE notification_channels DROP COLUMN ready;\n	2026-12-30 14:55:50.284698+00
50	core	45	0045_pilot_empty_endings.sql	2df01d8b4fff3fdef61ecf22bd3f66b3f8dfdf23f654c59e27853bf7778de0b3	UPDATE pilot_messages SET ending='failed' WHERE ending NOT IN ('', 'stopped', 'cut_off', 'declined', 'limit', 'failed');\nALTER TABLE pilot_messages ADD CONSTRAINT pilot_messages_ending_check CHECK ((ending = ANY (ARRAY[''::text, 'stopped'::text, 'cut_off'::text, 'declined'::text, 'limit'::text, 'failed'::text])));\n	2026-12-30 14:55:50.284698+00
51	core	46	0046_pilot_session_notes.sql	a33d37efcc13cf8576878d1f85ea5fedd709b3496712832a144f3e56e0d87125	DELETE FROM pilot_messages WHERE role NOT IN ('user', 'assistant', 'summary', 'reference');\nALTER TABLE pilot_messages ADD CONSTRAINT pilot_messages_role_check CHECK ((role = ANY (ARRAY['user'::text, 'assistant'::text, 'summary'::text, 'reference'::text])));\n	2026-12-30 14:55:50.284698+00
5	core	5	0005_wiki_tables.sql	bd31b4e0513365058457a868fa71d1d07c290f932f568ad1954fdb44a39c1fe9	DROP TABLE wiki_versions,\n wiki_files,\n wiki_draft_steps,\n wiki_draft_people,\n wiki_drafts,\n wiki_pages;\n	2026-12-30 14:55:50.284698+00
10	core	10	0010_webhooks_tables.sql	6cfee671d58fb474bf5d0faf894c055a8b68a52c71c2e17b2df1cfd2c73d69be	DROP TABLE webhook_projects,\n webhook_deliveries,\n webhooks;\n	2026-12-30 14:55:50.284698+00
30	core	25	0025_reminders_places.sql	f00ce9713c6e4f2d4d354ba6c3e980d6ecd0ca046bfee6ac9fd18b3b0c5fcf76	DROP INDEX reminders_item;\nALTER TABLE reminders DROP COLUMN item_id;\nALTER TABLE reminders DROP CONSTRAINT reminders_places_check;\nALTER TABLE reminders DROP COLUMN places;\n	2026-12-30 14:55:50.284698+00
55	core	50	0050_ai_model_compact_at.sql	07c1b12d5df15685881a157e1ede05e9b3fc02997740ed08c6ed0d20738c1eea	ALTER TABLE ai_models DROP COLUMN compact_at;\n	2026-12-30 14:55:50.284698+00
20	core	20	0020_codehosts_functions.sql	439ac76c937289f731ed3fc7579926dc125c89c408ba1ff259156562c58e806f	DROP TRIGGER forget_code_host ON code_hosts;\nDROP TRIGGER keep_app_host ON code_host_apps;\nDROP TRIGGER retire_app_host_bot ON code_host_apps;\nDROP FUNCTION forget_code_host(),\n host_bot(text),\n keep_app_host(),\n retire_app_host_bot(),\n retire_host_bot(text);\n	2026-12-30 14:55:50.284698+00
1	core	1	0001_accounts_tables.sql	7b7152b091940d11ceaee9ce0109e641d44a25151cc7d9991e4efe21e1994a4f	DROP TABLE workspace_logos,\n two_steps,\n two_step_challenges,\n sign_in_steps,\n sign_in_roles,\n sign_in_pauses,\n pending_sign_in_links,\n person_roles,\n sign_in_providers,\n sign_in_attempts,\n role_permissions,\n roles,\n password_links,\n passkeys,\n sign_in_identities,\n instance_history,\n calendar_links,\n bots,\n account_keys,\n people,\n instance_settings;\n	2026-12-30 14:55:50.284698+00
2	core	2	0002_apps_tables.sql	99ce4e66299dc34dcb0d48ac70075cd56a2f7cda0830695cd0cbf76fd52fb10f	DROP TABLE oauth_tokens,\n oauth_secrets,\n oauth_codes,\n oauth_grants,\n oauth_apps;\n	2026-12-30 14:55:50.284698+00
3	core	3	0003_projects_tables.sql	6c84f278434b52aa743d9a8f044f9e129090a02200204f60891b8f0b6cdee1e8	DROP TABLE workflow_label_defaults,\n project_states,\n project_members,\n project_field_options,\n project_fields,\n project_counters,\n modules,\n labels,\n cycles,\n projects,\n live_change_settings;\n	2026-12-30 14:55:50.284698+00
19	core	19	0019_pilot_functions.sql	8493b7f7c5336fa7ea4c62cbf3898f8b1718889db1a194d380e49394357daa23	DROP TRIGGER count_decision ON pilot_actions;\nDROP TRIGGER count_suggestion ON pilot_actions;\nDROP FUNCTION pilot_on(uuid),\n connection_can(uuid, uuid),\n connection_tool_can(uuid, text, uuid),\n count_suggestion(),\n pilot();\n	2026-12-30 14:55:50.284698+00
75	slack	8	0008_slack_files_actor_id.sql	72009bb782fd3fce3f0abac82a875c9159e72e065019dc7d2fdf51d3d790adf4	ALTER TABLE slack_files RENAME CONSTRAINT slack_files_actor_id_fkey TO slack_files_actor_fkey;\nALTER TABLE slack_files RENAME COLUMN actor_id TO actor;\n	2026-12-30 14:55:50.284698+00
4	core	4	0004_items_tables.sql	42eeb9de6e74bb6bf24d92a8fcc7e004d8a2abbff173ccca643f0791b974432f	DROP TABLE seen_changes,\n item_activities,\n code_host_objects,\n item_watchers,\n item_text_version_files,\n item_text_versions,\n item_reminders,\n item_relations,\n item_merge_rules,\n item_links,\n item_labels,\n item_former_keys,\n item_field_values,\n item_attachments,\n comment_reactions,\n item_comments,\n item_assignees,\n work_items,\n saved_view_choices,\n saved_views,\n missing_files,\n item_templates,\n files,\n discarded_files;\nDROP EXTENSION pg_trgm;\n	2026-12-30 14:55:50.284698+00
6	core	6	0006_notifications_tables.sql	be92d0bc51863ad8986980b71e773c4888b8650a9e60ff905626a9a88f8bf4cc	DROP TABLE notification_queue,\n quiet_hours,\n push_devices,\n notification_rules,\n notification_deliveries,\n notification_channel_settings,\n notification_channels,\n notification_accounts,\n inbox_queue,\n inbox_entries,\n delivery_settings,\n browser_notification_windows;\n	2026-12-30 14:55:50.284698+00
7	core	7	0007_ai_tables.sql	ad761526a16ce9829ae73cf2a402fd2d17082a1cb1d52901bcdfd9bd6a7ea271	DROP TABLE ai_usage,\n ai_account_models,\n ai_accounts,\n ai_models;\n	2026-12-30 14:55:50.284698+00
8	core	8	0008_pilot_tables.sql	09ebfe84ba6ab8a40c67cffdc103529a9975fef489fbc01c146352e01a512386	DROP TABLE pilot_tool_calls,\n pilot_counts,\n pilot_connection_tool_access,\n pilot_connection_states,\n pilot_connection_projects,\n pilot_connection_accounts,\n pilot_connection_access,\n pilot_connections,\n pilot_task_models,\n pilot_actions,\n pilot_settings,\n pilot_replies,\n pilot_ratings,\n pilot_project_settings,\n pilot_messages,\n pilot_request_calls,\n pilot_requests,\n pilot_session_projects,\n pilot_session_files,\n pilot_sessions;\n	2026-12-30 14:55:50.284698+00
9	core	9	0009_codehosts_tables.sql	28f38ff45333289f7d32254b529065687ce1dcb2e47a1d6bb629f6f82ebf1210	DROP TABLE project_repositories,\n item_code_links,\n code_host_repositories,\n code_host_deliveries,\n code_host_accounts,\n code_hosts,\n code_host_logins,\n code_host_apps;\n	2026-12-30 14:55:50.284698+00
11	core	11	0011_imports_tables.sql	50f8e45dfe36fffb122ca426f962fdfb6b699efa17580e5a300526705bbea8d4	DROP TABLE imported_items,\n item_imports,\n imported_comments;\n	2026-12-30 14:55:50.284698+00
12	core	12	0012_backups_tables.sql	a79cb713672ac2cb4e1f5887dcb987a802eaa808363457ddbd2d31be6abd96c5	DROP TABLE missing_backup_files,\n backup_storages,\n backup_settings,\n backup_runs,\n admin_notices;\n	2026-12-30 14:55:50.284698+00
13	core	13	0013_health_tables.sql	1e60f32ebacf03360a1aa180e395930a0b6f82265ba2f2576bb09880e7266a49	DROP TABLE integration_errors,\n background_work;\n	2026-12-30 14:55:50.284698+00
14	core	14	0014_accounts_functions.sql	5501fd7b1f5f7d1875a0fde5c237352fce4db79bcf903fe298861cf4ddddcbb0	DROP TRIGGER keep_known_time_zone ON people;\nDROP TRIGGER keys_changed ON account_keys;\nDROP TRIGGER keys_changed ON person_roles;\nDROP TRIGGER keys_changed ON people;\nDROP TRIGGER keys_changed ON role_permissions;\nDROP TRIGGER member_role_kind ON person_roles;\nDROP FUNCTION can(uuid, text),\n keep_known_time_zone(),\n keys_changed(),\n known_time_zone(text),\n member_role_kind(),\n must_link(uuid, uuid),\n time_zone(uuid),\n time_zones(),\n today(uuid);\n	2026-12-30 14:55:50.284698+00
15	core	15	0015_projects_functions.sql	c4ba8e8eedf668456453c4bf7d66e163fc4f393e5d10234d13beb9d76c130394	DROP TRIGGER announce_delete ON cycles;\nDROP TRIGGER announce_delete ON item_relations;\nDROP TRIGGER announce_delete ON labels;\nDROP TRIGGER announce_delete ON modules;\nDROP TRIGGER announce_delete ON project_fields;\nDROP TRIGGER announce_delete ON project_members;\nDROP TRIGGER announce_delete ON project_states;\nDROP TRIGGER announce_delete ON work_items;\nDROP TRIGGER announce_insert ON cycles;\nDROP TRIGGER announce_insert ON item_relations;\nDROP TRIGGER announce_insert ON labels;\nDROP TRIGGER announce_insert ON modules;\nDROP TRIGGER announce_insert ON project_fields;\nDROP TRIGGER announce_insert ON project_members;\nDROP TRIGGER announce_insert ON project_states;\nDROP TRIGGER announce_insert ON work_items;\nDROP TRIGGER announce_update ON cycles;\nDROP TRIGGER announce_update ON item_relations;\nDROP TRIGGER announce_update ON labels;\nDROP TRIGGER announce_update ON modules;\nDROP TRIGGER announce_update ON project_fields;\nDROP TRIGGER announce_update ON project_members;\nDROP TRIGGER announce_update ON project_states;\nDROP TRIGGER announce_update ON work_items;\nDROP TRIGGER default_state_aliases ON project_states;\nDROP FUNCTION announce_project(uuid),\n default_state_aliases(text),\n project_allows(uuid, uuid, text),\n project_can(uuid, uuid, text),\n projects_changed(),\n seed_labels(uuid),\n seed_state_aliases();\n	2026-12-30 14:55:50.284698+00
16	core	16	0016_items_functions.sql	8b35f5a23e24ceeca08917db8b0d2c648c90871ccb63f17dca3455ee86fdfa69	DROP TRIGGER announce_delete ON comment_reactions;\nDROP TRIGGER announce_delete ON item_activities;\nDROP TRIGGER announce_delete ON item_assignees;\nDROP TRIGGER announce_delete ON item_attachments;\nDROP TRIGGER announce_delete ON item_code_links;\nDROP TRIGGER announce_delete ON item_labels;\nDROP TRIGGER announce_delete ON item_links;\nDROP TRIGGER announce_delete ON item_merge_rules;\nDROP TRIGGER announce_insert ON pilot_replies;\nDROP TRIGGER announce_insert ON comment_reactions;\nDROP TRIGGER announce_insert ON item_activities;\nDROP TRIGGER announce_insert ON item_assignees;\nDROP TRIGGER announce_insert ON item_attachments;\nDROP TRIGGER announce_insert ON item_code_links;\nDROP TRIGGER announce_insert ON item_labels;\nDROP TRIGGER announce_insert ON item_links;\nDROP TRIGGER announce_insert ON item_merge_rules;\nDROP TRIGGER announce_update ON pilot_replies;\nDROP TRIGGER announce_update ON item_activities;\nDROP TRIGGER announce_update ON item_assignees;\nDROP TRIGGER announce_update ON item_attachments;\nDROP TRIGGER announce_update ON item_code_links;\nDROP TRIGGER announce_update ON item_labels;\nDROP TRIGGER announce_update ON item_links;\nDROP TRIGGER announce_update ON item_merge_rules;\nDROP TRIGGER blocker_changed ON item_activities;\nDROP TRIGGER find_mentions ON item_activities;\nDROP TRIGGER item_closed_at ON work_items;\nDROP TRIGGER rank_item ON work_items;\nDROP TRIGGER relation_scope ON item_relations;\nDROP TRIGGER saved_view_slug ON saved_views;\nDROP TRIGGER seed_project_view ON project_states;\nDROP TRIGGER touch_item ON item_activities;\nDROP TRIGGER work_item_parent_changed ON item_relations;\nDROP FUNCTION assignee_names(uuid),\n blocker_changed(),\n change_text(text, text),\n check_relation_parent(),\n field_words(uuid, text, text[]),\n file_usable(uuid, uuid),\n file_linked(uuid),\n find_mentions(),\n is_blocked(uuid),\n item_by_key(text, bigint),\n item_closed_at(),\n item_followers(uuid),\n items_changed(),\n mentioned(text),\n moved_state(uuid, uuid),\n names_one_file(text),\n note_blocked(uuid, uuid),\n plain_mentions(text),\n rank_item(),\n reactions_changed(),\n relation_scope(),\n saved_view_slug(),\n seed_project_view(uuid),\n seed_project_views(),\n standalone_file(uuid, uuid, bigint),\n text_files(text),\n text_mentions(uuid, uuid, text, text, uuid[]),\n touch_item();\n	2026-12-30 14:55:50.284698+00
17	core	17	0017_wiki_functions.sql	7fc32630a1cce353bc6d5424e4344ec24ad3122be66f34906339df46d8324d44	DROP TRIGGER keep_wiki_files ON wiki_pages;\nDROP TRIGGER keep_wiki_version ON wiki_pages;\nDROP TRIGGER number_wiki_file ON wiki_files;\nDROP FUNCTION keep_wiki_files(),\n keep_wiki_version(),\n number_wiki_file();\n	2026-12-30 14:55:50.284698+00
18	core	18	0018_notifications_functions.sql	bcf6dfba8c206c072ffac1412e055128667b65fe907c90dc439fced9fdf2ff07	DROP TRIGGER assign_people_only ON item_assignees;\nDROP TRIGGER queue_edited_mention ON item_activities;\nDROP TRIGGER queue_notification ON item_activities;\nDROP FUNCTION people_only(),\n queue_notification();\n	2026-12-30 14:55:50.284698+00
21	core	21	0021_webhooks_functions.sql	5ad4d0ceae531074f9f229139bfaede08f577c0005780b86d4e9e0f1a0c18fb3	DROP FUNCTION webhook_reads(webhooks, uuid);\n	2026-12-30 14:55:50.284698+00
22	github	1	0001_github_tables.sql	0cb3f5064b44887e7f114fda4e2350f9716ed3ec7e3047c243418a25c3051b51	DROP TABLE github_settings,\n github_installation_deliveries,\n github_accounts,\n github_account_states,\n github_registered_apps,\n github_observed_repositories,\n github_deliveries,\n github_app_registration_states;\n	2026-12-30 14:55:50.284698+00
23	github	2	0002_github_triggers.sql	a9ce0c64068139988c0ed5e71a2e7fa5543b49759d81841cf0ff885e84056c12	DROP TRIGGER github_forget_person ON people;\nDROP TRIGGER github_keep_login ON github_accounts;\nDROP TRIGGER github_keep_site ON github_registered_apps;\nDROP FUNCTION github_forget_person(),\n github_keep_login(),\n github_keep_site();\n	2026-12-30 14:55:50.284698+00
24	slack	1	0001_slack_tables.sql	ac7a36c2e6203a90024cec94b0070dfb2201d0e474a55135fb22505e4c0da158	DELETE FROM notification_deliveries WHERE provider='slack';\nDELETE FROM notification_channel_settings WHERE provider='slack';\nDELETE FROM notification_channels WHERE provider='slack';\nDROP TABLE slack_thread_posts,\n slack_sign_in_states,\n slack_sign_in_configs,\n slack_item_threads,\n slack_item_action_receipts,\n slack_files,\n slack_comment_messages,\n slack_account_links,\n slack_account_challenges,\n slack_workspace_connections,\n slack_pending_apps,\n slack_item_messages,\n slack_install_states,\n slack_app_names,\n slack_app_configurations;\n	2026-12-30 14:55:50.284698+00
25	slack	2	0002_slack_triggers.sql	2c3d895947b46bf161232f3b3e294532e7520669ff57047171e57d54b32f20dd	DROP TRIGGER slack_announce_delete ON slack_item_threads;\nDROP TRIGGER slack_announce_insert ON slack_item_threads;\nDROP TRIGGER slack_announce_update ON slack_item_threads;\nDROP TRIGGER slack_drop_deliveries ON slack_account_links;\nDROP TRIGGER slack_keep_notification_account ON slack_account_links;\nDROP TRIGGER slack_queue_thread_post ON item_activities;\nDROP FUNCTION slack_drop_deliveries(),\n slack_keep_notification_account(),\n slack_queue_thread_post();\n	2026-12-30 14:55:50.284698+00
27	slack	3	0003_slack_reminder_channels.sql	f2f7ecfea62fe8a64a5a7b8fedbe2daa91716a6190d40339c103471cbbe7f3d9	UPDATE notification_channel_settings SET reminders = false WHERE person_id IS NULL AND provider = 'slack';\n	2026-12-30 14:55:50.284698+00
28	core	23	0023_reminders_permissions.sql	eb4c86a7b9d066845a9943a605bcd58bd2e7a9002d71f29a41889f2341f52803	DELETE FROM role_permissions WHERE kind = 'instance' AND permission IN ('reminders.read', 'reminders.write');\n	2026-12-30 14:55:50.284698+00
29	core	24	0024_reminders_retry.sql	f6bcc4da48e2ca126f0836d65ddafa9fa7ee6f7403ed9ba0e85877c429048dca	DROP INDEX reminder_runs_pending;\nUPDATE reminder_runs SET deliver_at = greatest(deliver_at, retry_at) WHERE pending <> '{}'::text[];\nALTER TABLE reminder_runs DROP COLUMN retry_at;\nCREATE INDEX reminder_runs_pending ON reminder_runs (deliver_at) WHERE pending <> '{}'::text[];\n	2026-12-30 14:55:50.284698+00
31	core	26	0026_notifications_comment_history.sql	3fb0b343c2d160184098dff5bcf8d97f3f841699b597903613876c3463805ee4	DROP TRIGGER queue_notification ON item_activities;\nCREATE TRIGGER queue_notification AFTER INSERT ON item_activities FOR EACH ROW WHEN (((new.field <> ALL (ARRAY['reminder'::text, 'code'::text, 'comment deleted'::text, 'comment edited'::text])) AND (new.via <> ALL (ARRAY['import'::text, 'restore'::text])))) EXECUTE FUNCTION queue_notification();\nCREATE TRIGGER queue_edited_mention AFTER UPDATE OF mentions ON item_activities FOR EACH ROW WHEN ((old.mentions IS DISTINCT FROM new.mentions)) EXECUTE FUNCTION queue_notification();\n\nCREATE OR REPLACE FUNCTION queue_notification() RETURNS trigger\n    LANGUAGE plpgsql\n    AS $$\nBEGIN\n IF TG_OP='INSERT' THEN\n  INSERT INTO notification_queue(activity_id) VALUES(NEW.id);\n ELSE\n  INSERT INTO notification_queue(activity_id,recipients)\n  SELECT NEW.id,array_agg(x) FROM unnest(NEW.mentions) x WHERE x<>ALL(OLD.mentions) HAVING count(*)>0;\n END IF;\n RETURN NULL;\nEND $$;\n\nCREATE OR REPLACE FUNCTION find_mentions() RETURNS trigger\n    LANGUAGE plpgsql\n    AS $$\nBEGIN\n IF NEW.field='comment' THEN RETURN NEW; END IF;\n IF NEW.field<>'description' THEN\n  NEW.mentions := '{}';\n  RETURN NEW;\n END IF;\n NEW.mentions := text_mentions(NEW.item_id,NEW.actor,NEW.new_value,\n  CASE WHEN TG_OP='UPDATE' THEN OLD.new_value ELSE coalesce(NEW.old_value,'') END,\n  CASE WHEN TG_OP='UPDATE' THEN OLD.mentions ELSE '{}' END);\n RETURN NEW;\nEND\n$$;\n	2026-12-30 14:55:50.284698+00
32	core	27	0027_accounts_email_settings.sql	f11876496a2b33ba86edc7605cc77f3e1a4eda920690e22c410971451659f460	ALTER TABLE instance_settings DROP COLUMN sealed_email_secrets;\nALTER TABLE instance_settings DROP COLUMN email_settings;\n	2026-12-30 14:55:50.284698+00
34	core	29	0029_pilot_sessions_rename.sql	1f3038c87d5b2b35d609fb23fa73958ff0f3b3d81802d8d8633aa23144745cd4	UPDATE schema_history SET down=regexp_replace(regexp_replace(regexp_replace(down,\n '\\mpilot_sessions\\M','pilot_chats','g'),'\\mpilot_session_files\\M','pilot_chat_files','g'),'\\mpilot_session_projects\\M','pilot_chat_projects','g');\nUPDATE schema_detached SET on_table='pilot_chats' WHERE on_table='pilot_sessions';\nUPDATE schema_detached SET definition=regexp_replace(definition,'\\mpilot_sessions\\M','pilot_chats','g');\n\nALTER TABLE reminders RENAME CONSTRAINT reminders_session_id_fkey TO reminders_chat_id_fkey;\nALTER TABLE reminders RENAME COLUMN session_id TO chat_id;\nALTER INDEX pilot_replies_session RENAME TO pilot_replies_chat;\nALTER TABLE pilot_replies RENAME CONSTRAINT pilot_replies_session_id_fkey TO pilot_replies_chat_id_fkey;\nALTER TABLE pilot_replies RENAME COLUMN session_id TO chat_id;\nALTER INDEX pilot_suggestions_session RENAME TO pilot_suggestions_chat;\nALTER TABLE pilot_actions RENAME CONSTRAINT pilot_suggestions_session_id_fkey TO pilot_suggestions_chat_id_fkey;\nALTER TABLE pilot_actions RENAME COLUMN session_id TO chat_id;\nALTER INDEX pilot_messages_session RENAME TO pilot_messages_chat;\nALTER TABLE pilot_messages RENAME CONSTRAINT pilot_messages_session_id_fkey TO pilot_messages_chat_id_fkey;\nALTER TABLE pilot_messages RENAME COLUMN session_id TO chat_id;\nALTER TABLE pilot_requests RENAME CONSTRAINT pilot_requests_session_id_fkey TO pilot_requests_chat_id_fkey;\nALTER TABLE pilot_requests RENAME COLUMN session_id TO chat_id;\n\nALTER TABLE pilot_session_projects RENAME CONSTRAINT pilot_session_projects_session_id_fkey TO pilot_chat_projects_chat_id_fkey;\nALTER TABLE pilot_session_projects RENAME CONSTRAINT pilot_session_projects_pkey TO pilot_chat_projects_pkey;\nALTER TABLE pilot_session_projects RENAME COLUMN session_id TO chat_id;\nALTER TABLE pilot_session_projects RENAME TO pilot_chat_projects;\n\nALTER INDEX pilot_session_files_file RENAME TO pilot_chat_files_file;\nALTER TABLE pilot_session_files RENAME CONSTRAINT pilot_session_files_id_fkey TO pilot_chat_files_id_fkey;\nALTER TABLE pilot_session_files RENAME CONSTRAINT pilot_session_files_session_id_fkey TO pilot_chat_files_chat_id_fkey;\nALTER TABLE pilot_session_files RENAME CONSTRAINT pilot_session_files_pkey TO pilot_chat_files_pkey;\nALTER TABLE pilot_session_files RENAME COLUMN session_id TO chat_id;\nALTER TABLE pilot_session_files RENAME TO pilot_chat_files;\n\nALTER INDEX pilot_sessions_item RENAME TO pilot_chats_item;\nALTER INDEX pilot_sessions_archived RENAME TO pilot_chats_archived;\nALTER INDEX pilot_sessions_used RENAME TO pilot_chats_used;\nALTER INDEX pilot_sessions_owner RENAME TO pilot_chats_owner;\nALTER TABLE pilot_sessions RENAME CONSTRAINT pilot_sessions_person_id_fkey TO pilot_chats_person_id_fkey;\nALTER TABLE pilot_sessions RENAME CONSTRAINT pilot_sessions_page_id_fkey TO pilot_chats_page_id_fkey;\nALTER TABLE pilot_sessions RENAME CONSTRAINT pilot_sessions_model_id_fkey TO pilot_chats_model_id_fkey;\nALTER TABLE pilot_sessions RENAME CONSTRAINT pilot_sessions_item_id_fkey TO pilot_chats_item_id_fkey;\nALTER TABLE pilot_sessions RENAME CONSTRAINT pilot_sessions_pkey TO pilot_chats_pkey;\nALTER TABLE pilot_sessions RENAME CONSTRAINT pilot_sessions_title_check TO pilot_chats_title_check;\nALTER TABLE pilot_sessions RENAME CONSTRAINT pilot_sessions_surface_check TO pilot_chats_category_check;\nALTER TABLE pilot_sessions RENAME COLUMN surface TO category;\nALTER TABLE pilot_sessions RENAME TO pilot_chats;\n\nCREATE OR REPLACE FUNCTION file_linked(file uuid) RETURNS boolean\n    LANGUAGE sql STABLE\n    AS $$\n SELECT EXISTS(SELECT 1 FROM item_attachments WHERE id=file) OR EXISTS(SELECT 1 FROM wiki_files WHERE id=file)\n  OR EXISTS(SELECT 1 FROM pilot_chat_files WHERE id=file) OR EXISTS(SELECT 1 FROM item_text_version_files WHERE file_id=file)\n$$;\nCREATE OR REPLACE FUNCTION file_usable(person uuid, file uuid) RETURNS boolean\n    LANGUAGE sql STABLE\n    AS $$\n SELECT EXISTS(SELECT 1 FROM files f WHERE f.id=file AND f.uploaded_by=person AND NOT file_linked(f.id))\n  OR EXISTS(SELECT 1 FROM item_attachments a JOIN work_items w ON w.id=a.item_id\n   WHERE a.id=file AND a.deleted_at IS NULL AND (NOT a.draft OR a.uploaded_by=person) AND project_can(w.project_id,person,'project.read'))\n  OR EXISTS(SELECT 1 FROM wiki_files x WHERE x.id=file AND (x.page_id IS NULL AND x.uploaded_by=person\n   OR can(person,'wiki.read') AND EXISTS(SELECT 1 FROM wiki_pages w WHERE w.id=x.page_id AND w.deleted_at IS NULL AND (w.private_to IS NULL OR w.private_to=person))))\n  OR EXISTS(SELECT 1 FROM pilot_chat_files x JOIN pilot_chats c ON c.id=x.chat_id WHERE x.id=file AND c.person_id=person)\n$$;\n	2026-12-30 14:55:50.284698+00
35	core	30	0030_pilot_sessions_places.sql	ab9812022947d9df9658fdc8022e90d2b4bfb41ee05f33eb5e72d39b94a57ae9	ALTER TABLE pilot_requests DROP COLUMN delivered;\nALTER TABLE pilot_messages DROP COLUMN origin;\nDROP INDEX pilot_sessions_place;\nALTER TABLE pilot_sessions DROP COLUMN place, DROP COLUMN place_key;\n	2026-12-30 14:55:50.284698+00
36	core	31	0031_pilot_settings_session_gap.sql	af7865a624507009bac5a7ceef3f7c36c7cbc1b4f86634836a85411542f921ad	ALTER TABLE pilot_settings DROP COLUMN session_gap_hours;\n	2026-12-30 14:55:50.284698+00
54	core	49	0049_pilot_answer_budgets.sql	06a7ef9cd92129c4a59c5754c5cacc961a73f11666a0d7d8a2ebbc58765f5cac	ALTER TABLE pilot_settings DROP COLUMN answer_lookups, DROP COLUMN sub_session_lookups, DROP COLUMN answer_tokens,\n DROP COLUMN sub_session_minutes;\n	2026-12-30 14:55:50.284698+00
37	core	32	0032_pilot_waiting_messages.sql	3137a96aac97fe6780b7076ba42931be2931dd55afdfe987f3b31897d6899d0f	ALTER TABLE pilot_settings DROP COLUMN restart_resume_minutes, DROP COLUMN sessions_at_once, DROP COLUMN waiting_messages;\nALTER TABLE pilot_requests DROP COLUMN failure, DROP COLUMN trigger;\nDROP INDEX pilot_messages_words;\nDROP INDEX pilot_messages_waiting;\nALTER TABLE pilot_messages DROP COLUMN text, DROP COLUMN state;\n	2026-12-30 14:55:50.284698+00
38	core	33	0033_pilot_actions.sql	a0fa8ca045eb1d033985aba336c98178929ddcc44371f8ee07feebf3a31c69b4	UPDATE schema_history SET down=regexp_replace(down,'\\mpilot_actions\\M','pilot_suggestions','g');\nUPDATE schema_detached SET on_table='pilot_suggestions' WHERE on_table='pilot_actions';\nUPDATE schema_detached SET definition=regexp_replace(definition,'\\mpilot_actions\\M','pilot_suggestions','g');\n-- Suggestions knew only changes to items: other actions go, and states they did not have become dismissed.\nDELETE FROM pilot_actions WHERE kind NOT IN ('create_item','update_item') OR project_id IS NULL OR kind='update_item' AND item_id IS NULL;\nUPDATE pilot_actions SET status='dismissed' WHERE status NOT IN ('open','applied','dismissed','undone');\nDROP INDEX pilot_actions_request;\nALTER TABLE pilot_actions ADD COLUMN is_new boolean;\nUPDATE pilot_actions SET is_new=(kind='create_item');\nALTER TABLE pilot_actions DROP CONSTRAINT pilot_actions_request_id_fkey, DROP COLUMN expires_at, DROP COLUMN failure, DROP COLUMN result,\n DROP COLUMN reason, DROP COLUMN needs_approval, DROP COLUMN needs, DROP COLUMN request_id, DROP COLUMN kind,\n ALTER COLUMN is_new SET NOT NULL, ALTER COLUMN project_id SET NOT NULL;\nALTER TABLE pilot_actions RENAME COLUMN input TO fields;\nALTER TABLE pilot_actions ADD CONSTRAINT pilot_suggestions_check CHECK ((is_new OR (item_id IS NOT NULL))),\n ADD CONSTRAINT pilot_suggestions_status_check CHECK ((status = ANY (ARRAY['open'::text, 'applied'::text, 'dismissed'::text, 'undone'::text])));\nALTER INDEX pilot_actions_project RENAME TO pilot_suggestions_project;\nALTER INDEX pilot_actions_item RENAME TO pilot_suggestions_item;\nALTER INDEX pilot_actions_session RENAME TO pilot_suggestions_session;\nALTER TABLE pilot_actions RENAME CONSTRAINT pilot_actions_project_id_fkey TO pilot_suggestions_project_id_fkey;\nALTER TABLE pilot_actions RENAME CONSTRAINT pilot_actions_item_id_fkey TO pilot_suggestions_item_id_fkey;\nALTER TABLE pilot_actions RENAME CONSTRAINT pilot_actions_session_id_fkey TO pilot_suggestions_session_id_fkey;\nALTER TABLE pilot_actions RENAME CONSTRAINT pilot_actions_pkey TO pilot_suggestions_pkey;\nALTER TABLE pilot_actions RENAME TO pilot_suggestions;\n	2026-12-30 14:55:50.284698+00
39	core	34	0034_pilot_settings_cards.sql	d7b461fba2af55c1b1687576ad43572718e1f741a734b52cb8d23ffe0ac42a80	ALTER TABLE pilot_settings DROP COLUMN card_refresh_minutes, DROP COLUMN card_hours, DROP COLUMN create_card_hours;\n	2026-12-30 14:55:50.284698+00
40	core	35	0035_pilot_act_mode.sql	7399a1e92c07b87eadcda4ffc6cc9c53e12831ac2d5f6ec8cff3b3ac84f2f3b5	ALTER TABLE pilot_settings DROP COLUMN highest_mode;\nUPDATE pilot_project_settings SET mode='propose' WHERE mode='act';\nALTER TABLE pilot_project_settings DROP CONSTRAINT pilot_project_settings_mode_check,\n ADD CONSTRAINT pilot_project_settings_mode_check CHECK ((mode = ANY (ARRAY['off'::text, 'read'::text, 'propose'::text])));\n	2026-12-30 14:55:50.284698+00
69	github	5	0005_github_sealed_columns.sql	dbda90ea7105dea6cacf8f7a496b69835e43f4ca0ea2681d6226556700cf55ac	ALTER TABLE github_settings RENAME COLUMN sealed_secret TO encrypted_secret;\nALTER TABLE github_registered_apps RENAME COLUMN sealed_credentials TO encrypted_credentials;\nALTER TABLE github_accounts RENAME COLUMN sealed_token TO encrypted_token;\nALTER TABLE github_account_states RENAME COLUMN sealed_verifier TO encrypted_verifier;\n	2026-12-30 14:55:50.284698+00
41	core	36	0036_pilot_replies_slim.sql	054bfcf0c048e090c522447efd617b22c998db42df2a3450f5f0482b5b78f343	ALTER TABLE pilot_messages DROP COLUMN audience;\nALTER TABLE pilot_replies ADD COLUMN item_id uuid, ADD COLUMN person_id uuid, ADD COLUMN session_id uuid, ADD COLUMN status text DEFAULT 'running'::text NOT NULL,\n ADD COLUMN message text DEFAULT ''::text NOT NULL, ADD COLUMN created_at timestamp with time zone DEFAULT now() NOT NULL, ADD COLUMN private_answer text;\nUPDATE pilot_replies r SET item_id=c.item_id,person_id=c.author,created_at=c.created_at FROM item_comments c WHERE c.id=r.question_id;\nUPDATE pilot_replies r SET session_id=q.session_id,message=q.failure,\n status=CASE WHEN r.answer_id IS NOT NULL OR q.status='done' THEN 'done' WHEN q.status='running' THEN 'running' ELSE 'failed' END\n FROM pilot_requests q WHERE q.id=r.request_id;\nUPDATE pilot_replies r SET private_answer=nullif(m.text,'') FROM pilot_messages m\n WHERE r.answer_id IS NULL AND m.id=(SELECT max(x.id) FROM pilot_messages x WHERE x.request_id=r.request_id AND x.role='assistant');\nUPDATE pilot_replies SET status='failed' WHERE request_id IS NULL AND answer_id IS NULL;\nALTER TABLE pilot_replies DROP COLUMN request_id, ALTER COLUMN item_id SET NOT NULL, ALTER COLUMN person_id SET NOT NULL,\n ADD CONSTRAINT pilot_replies_status_check CHECK ((status = ANY (ARRAY['running'::text, 'done'::text, 'failed'::text]))),\n ADD CONSTRAINT pilot_replies_session_id_fkey FOREIGN KEY (session_id) REFERENCES pilot_sessions(id) ON DELETE SET NULL,\n ADD CONSTRAINT pilot_replies_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE,\n ADD CONSTRAINT pilot_replies_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE;\nCREATE INDEX pilot_replies_session ON pilot_replies (session_id);\nCREATE INDEX pilot_replies_item ON pilot_replies (item_id);\nCREATE TRIGGER announce_insert AFTER INSERT ON pilot_replies REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();\nCREATE TRIGGER announce_update AFTER UPDATE ON pilot_replies REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();\n	2026-12-30 14:55:50.284698+00
43	core	38	0038_pilot_reasoning_models.sql	d1a05eca409eb894e9c2590f4d82254521930e42dd91b1d6e2d4bab65fea5667	DELETE FROM pilot_task_models WHERE task='reasoning';\n	2026-12-30 14:55:50.284698+00
44	core	39	0039_pilot_reference_messages.sql	0d3504752521b59b1844e83429b2918065af6e463b2cd4f86210b1366e000c3c	DELETE FROM pilot_messages WHERE role='reference';\nALTER TABLE pilot_messages DROP COLUMN refers_until_id, DROP COLUMN refers_session_id,\n DROP CONSTRAINT pilot_messages_role_check,\n ADD CONSTRAINT pilot_messages_role_check CHECK ((role = ANY (ARRAY['user'::text, 'assistant'::text, 'summary'::text])));\n	2026-12-30 14:55:50.284698+00
45	core	40	0040_pilot_sub_sessions.sql	77233e6e46e80aec13309efc769430c3c0f8c12cb609b8e68a260af33b9800f1	ALTER TABLE pilot_settings DROP COLUMN progress_minutes, DROP COLUMN reasoning_minutes, DROP COLUMN answer_minutes,\n DROP COLUMN reasoning_at_once, DROP COLUMN sub_sessions;\nALTER TABLE pilot_requests DROP COLUMN sub, DROP COLUMN model_list;\nDELETE FROM pilot_sessions WHERE parent_id IS NOT NULL;\nALTER TABLE pilot_sessions DROP COLUMN parent_id;\n	2026-12-30 14:55:50.284698+00
46	core	41	0041_pilot_memories.sql	429f029b35bf6ed4260af9b59c6fa39692dd692a78884c650a2e9b7dfdbd58a2	DELETE FROM role_permissions WHERE kind = 'instance' AND permission IN ('memories.read', 'memories.write');\nALTER TABLE pilot_settings DROP COLUMN memory_limit, DROP COLUMN memory;\nALTER TABLE people DROP COLUMN pilot_memory;\nDROP TABLE pilot_memories;\n	2026-12-30 14:55:50.284698+00
47	core	42	0042_pilot_places_off.sql	f70a68e1dd525cc4f128f2452d5d7225a46662b6a8a24ba94dbcf028893bfddb	ALTER TABLE pilot_settings DROP COLUMN surfaces_off;\n	2026-12-30 14:55:50.284698+00
48	core	43	0043_pilot_nearby_context.sql	e5f562ddc19490ca83c71173650c3478d631b9be77a127afad991a826fe8e6a8	ALTER TABLE pilot_settings DROP COLUMN nearby_hours, DROP COLUMN nearby_exchanges;\n	2026-12-30 14:55:50.284698+00
52	core	47	0047_pilot_model_roles.sql	5b78c59c8caad693d07d57834d61d154511e5afbd4f592d0cd313997061553e4	DELETE FROM pilot_task_models WHERE task='collector';\nUPDATE pilot_task_models SET task='general' WHERE task='main';\nUPDATE pilot_task_models SET task='reasoning' WHERE task='advisor';\nUPDATE pilot_requests SET model_list='general' WHERE model_list IN ('main','collector');\nUPDATE pilot_requests SET model_list='reasoning' WHERE model_list='advisor';\nALTER TABLE pilot_settings DROP CONSTRAINT pilot_settings_advisor_at_once_check;\nALTER TABLE pilot_settings RENAME CONSTRAINT pilot_settings_collector_minutes_check TO pilot_settings_reasoning_minutes_check;\nALTER TABLE pilot_settings RENAME COLUMN collector_minutes TO reasoning_minutes;\nALTER TABLE pilot_settings RENAME COLUMN advisor_at_once TO reasoning_at_once;\nUPDATE pilot_settings SET reasoning_at_once=least(reasoning_at_once,sub_sessions);\nALTER TABLE pilot_settings ADD CONSTRAINT pilot_settings_reasoning_at_once_check CHECK (((reasoning_at_once >= 0) AND (reasoning_at_once <= sub_sessions)));\n	2026-12-30 14:55:50.284698+00
53	core	48	0048_pilot_question_kinds.sql	03bdc7387b7023f7a1c06e9b17a36ef03b84fd6319c126b714b916829a32eefa	ALTER TABLE pilot_settings DROP COLUMN helper_tokens;\nALTER TABLE pilot_requests DROP COLUMN question_kind;\n	2026-12-30 14:55:50.284698+00
56	github	3	0003_github_forget_in_provider.sql	54300f7c0b932250a1aeb8d0e93403947ba4574d1a9708aff8740efbf6dd8ee1	CREATE FUNCTION github_forget_person() RETURNS trigger\n    LANGUAGE plpgsql\n    AS $$\nBEGIN\n DELETE FROM github_accounts WHERE person_id=NEW.id;\n DELETE FROM github_account_states WHERE person_id=NEW.id;\n DELETE FROM github_app_registration_states WHERE actor=NEW.id;\n RETURN NULL;\nEND $$;\n\nCREATE TRIGGER github_forget_person AFTER UPDATE OF deleted_at ON people FOR EACH ROW WHEN (((old.deleted_at IS NULL) AND (new.deleted_at IS NOT NULL))) EXECUTE FUNCTION github_forget_person();\n	2026-12-30 14:55:50.284698+00
57	core	51	0051_externalconversations_tables.sql	e3f04219c411a1e322645f6650bc8376ab65068d9cad3a59cb21bd1efdd586de	DROP TABLE external_conversation_posts,\n item_external_conversation_links,\n external_conversation_objects;\n	2026-12-30 14:55:50.284698+00
58	core	52	0052_externalconversations_functions.sql	67098999d3289b5ee32bb9384557229d4d77a46d46394efa56b1a81964f98b63	DROP TRIGGER announce_delete ON item_external_conversation_links;\nDROP TRIGGER announce_insert ON item_external_conversation_links;\nDROP TRIGGER announce_update ON item_external_conversation_links;\nDROP TRIGGER queue_external_conversation_post ON item_activities;\nDROP FUNCTION queue_external_conversation_post();\n	2026-12-30 14:55:50.284698+00
70	slack	7	0007_slack_sealed_columns.sql	b44d382e2fa62dd8e8b571af5c5eed73ad87658d8f247191d359b7326334948e	ALTER TABLE slack_workspace_connections RENAME COLUMN sealed_token TO encrypted_token;\nALTER TABLE slack_workspace_connections RENAME COLUMN sealed_signing_secret TO encrypted_signing_secret;\nALTER TABLE slack_sign_in_configs RENAME COLUMN sealed_client_secret TO encrypted_client_secret;\nALTER TABLE slack_pending_apps RENAME COLUMN sealed_token TO encrypted_token;\nALTER TABLE slack_pending_apps RENAME COLUMN sealed_signing_secret TO encrypted_signing_secret;\nALTER TABLE slack_pending_apps RENAME COLUMN sealed_client_secret TO encrypted_client_secret;\nALTER TABLE slack_app_configurations RENAME COLUMN sealed_refresh_token TO encrypted_refresh_token;\nALTER TABLE slack_app_configurations RENAME COLUMN sealed_access_token TO encrypted_access_token;\n	2026-12-30 14:55:50.284698+00
59	slack	4	0004_slack_external_conversations.sql	944673f76b89bf6fe631885ac0d74c06637634b4958e0d60a935aa6346f85c79	CREATE TABLE slack_item_threads (\n    one boolean DEFAULT true NOT NULL,\n    team_id text NOT NULL,\n    channel_id text NOT NULL,\n    thread_ts text NOT NULL,\n    item_id uuid NOT NULL,\n    linked_by uuid,\n    linked_at timestamp with time zone DEFAULT now() NOT NULL,\n    id uuid DEFAULT gen_random_uuid() NOT NULL,\n    updates_by uuid,\n    CONSTRAINT slack_item_threads_one_check CHECK (one),\n    CONSTRAINT slack_item_threads_id_key UNIQUE (id),\n    CONSTRAINT slack_item_threads_pkey PRIMARY KEY (team_id, channel_id, thread_ts, item_id),\n    CONSTRAINT slack_item_threads_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE,\n    CONSTRAINT slack_item_threads_linked_by_fkey FOREIGN KEY (linked_by) REFERENCES people(id) ON DELETE SET NULL,\n    CONSTRAINT slack_item_threads_one_fkey FOREIGN KEY (one) REFERENCES slack_workspace_connections(one) ON DELETE CASCADE,\n    CONSTRAINT slack_item_threads_updates_by_fkey FOREIGN KEY (updates_by) REFERENCES people(id) ON DELETE SET NULL\n);\nCREATE INDEX slack_item_threads_item ON slack_item_threads (item_id);\n\nCREATE TABLE slack_thread_posts (\n    thread_id uuid NOT NULL,\n    activity_id bigint NOT NULL,\n    shared_by uuid,\n    due_at timestamp with time zone DEFAULT (now() + '00:00:20'::interval) NOT NULL,\n    attempts integer DEFAULT 0 NOT NULL,\n    sent_at timestamp with time zone,\n    CONSTRAINT slack_thread_posts_pkey PRIMARY KEY (thread_id, activity_id),\n    CONSTRAINT slack_thread_posts_activity_id_fkey FOREIGN KEY (activity_id) REFERENCES item_activities(id) ON DELETE CASCADE,\n    CONSTRAINT slack_thread_posts_shared_by_fkey FOREIGN KEY (shared_by) REFERENCES people(id) ON DELETE CASCADE,\n    CONSTRAINT slack_thread_posts_thread_id_fkey FOREIGN KEY (thread_id) REFERENCES slack_item_threads(id) ON DELETE CASCADE\n);\nCREATE INDEX slack_thread_posts_due ON slack_thread_posts (due_at) WHERE (sent_at IS NULL);\n\n-- A thread belongs to the connected workspace; without one there is none to keep.\nINSERT INTO slack_item_threads(team_id,channel_id,thread_ts,item_id,linked_by,linked_at,updates_by)\nSELECT c.team_id,o.channel,o.thread,l.item_id,l.linked_by,l.linked_at,l.updates_by\nFROM item_external_conversation_links l JOIN external_conversation_objects o ON o.id=l.object_id AND o.provider='slack' AND o.message=''\nCROSS JOIN slack_workspace_connections c;\nINSERT INTO slack_thread_posts(thread_id,activity_id,shared_by,due_at,attempts,sent_at)\nSELECT t.id,x.activity_id,x.shared_by,x.due_at,x.attempts,x.sent_at\nFROM external_conversation_posts x JOIN external_conversation_objects o ON o.id=x.object_id AND o.provider='slack'\nJOIN slack_item_threads t ON t.item_id=x.item_id AND t.channel_id=o.channel AND t.thread_ts=o.thread;\nDELETE FROM external_conversation_objects WHERE provider='slack';\n\nCREATE FUNCTION slack_queue_thread_post() RETURNS trigger\n    LANGUAGE plpgsql\n    AS $$\nBEGIN\n INSERT INTO slack_thread_posts(thread_id,activity_id)\n SELECT t.id,NEW.id FROM slack_item_threads t\n WHERE t.item_id=NEW.item_id AND t.updates_by IS NOT NULL AND NEW.field IN ('state','assignee');\n RETURN NEW;\nEND $$;\n\nCREATE TRIGGER slack_announce_delete AFTER DELETE ON slack_item_threads REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();\n\nCREATE TRIGGER slack_announce_insert AFTER INSERT ON slack_item_threads REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();\n\nCREATE TRIGGER slack_announce_update AFTER UPDATE ON slack_item_threads REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();\n\nCREATE TRIGGER slack_queue_thread_post AFTER INSERT ON item_activities FOR EACH ROW WHEN ((new.via <> 'import'::text)) EXECUTE FUNCTION slack_queue_thread_post();\n	2026-12-30 14:55:50.284698+00
61	slack	5	0005_slack_keep_workspace.sql	41d662eb438c423a9d2900dbf1fefae5d811d4555f4f320ae4f6e8c93a855e02	ALTER TABLE slack_pending_apps DROP COLUMN team_id, DROP COLUMN team_name, DROP COLUMN bot_id, DROP COLUMN encrypted_token;\nDELETE FROM slack_workspace_connections WHERE disconnected_at IS NOT NULL;\nALTER TABLE slack_workspace_connections DROP CONSTRAINT slack_workspace_connections_token_check,\n DROP COLUMN disconnected_at, ALTER COLUMN encrypted_token SET NOT NULL;\n	2026-12-30 14:55:50.284698+00
62	core	54	0054_access_pilot_permissions.sql	73851b0aa2d909976620ac9028b546068e4b421ecdc4494b06c0355460decf82	UPDATE oauth_grants SET rights = array_replace(rights, 'pilot.use', 'ai.use') WHERE 'pilot.use' = ANY (rights);\nUPDATE oauth_codes SET rights = array_replace(rights, 'pilot.use', 'ai.use') WHERE 'pilot.use' = ANY (rights);\nUPDATE oauth_apps SET rights = array_replace(rights, 'pilot.use', 'ai.use') WHERE 'pilot.use' = ANY (rights);\nDELETE FROM role_permissions WHERE permission = 'pilot.manage';\nUPDATE role_permissions SET permission = 'ai.use' WHERE permission = 'pilot.use';\n	2026-12-30 14:55:50.284698+00
63	core	55	0055_pilot_requests_surface.sql	f26770dc27ea9d931b6fcf45c6d5917247b45ec696957726a6dc14086865058e	ALTER TABLE pilot_requests RENAME COLUMN surface TO category;\n	2026-12-30 14:55:50.284698+00
64	core	56	0056_pilot_actions_file_session.sql	9b145c3777bf76faba5125cb996073441178826ed3c760e43a60a2d886f1ff9d	UPDATE pilot_actions a SET input = (\n    SELECT jsonb_agg(CASE WHEN jsonb_typeof(f -> 'file') = 'object' AND f -> 'file' ? 'session'\n        THEN jsonb_set(f, '{file}', (f -> 'file') - 'session' || jsonb_build_object('chat', f -> 'file' -> 'session')) ELSE f END ORDER BY n)\n    FROM jsonb_array_elements(a.input) WITH ORDINALITY AS x (f, n))\nWHERE jsonb_typeof(a.input) = 'array' AND jsonb_path_exists(a.input, '$[*].file.session');\n	2026-12-30 14:55:50.284698+00
74	github	6	0006_github_registration_actor_id.sql	18dd141e348d3aa28ed92cf4698bb12f2064a743aa287a707495447f34aa1078	ALTER TABLE github_app_registration_states RENAME CONSTRAINT github_app_registration_states_actor_id_fkey TO github_app_registration_states_actor_fkey;\nALTER TABLE github_app_registration_states RENAME COLUMN actor_id TO actor;\n	2026-12-30 14:55:50.284698+00
65	github	4	0004_github_drop_code_host_triggers.sql	2a7124a85cf6ef01a0f5561e44313003986078143867eea1b8a640a03347b4a8	CREATE FUNCTION github_keep_login() RETURNS trigger\n    LANGUAGE plpgsql\n    AS $$\nBEGIN\n IF TG_OP<>'INSERT' THEN\n  DELETE FROM code_host_logins WHERE site='github' AND person_id=OLD.person_id;\n END IF;\n IF TG_OP<>'DELETE' THEN\n  INSERT INTO code_host_logins(site,person_id,login) VALUES ('github',NEW.person_id,NEW.login)\n  ON CONFLICT (site,person_id) DO UPDATE SET login=EXCLUDED.login;\n END IF;\n RETURN NULL;\nEND $$;\n\nCREATE FUNCTION github_keep_site() RETURNS trigger\n    LANGUAGE plpgsql\n    AS $$\nBEGIN\n IF TG_OP='DELETE' THEN\n  DELETE FROM code_host_apps WHERE kind='github';\n ELSE\n  INSERT INTO code_host_apps(kind,name,installation_id,address) VALUES ('github','GitHub',NEW.active_installation_id,NEW.address)\n  ON CONFLICT (kind) DO UPDATE SET installation_id=EXCLUDED.installation_id,address=EXCLUDED.address;\n END IF;\n RETURN NULL;\nEND $$;\n\nCREATE TRIGGER github_keep_login AFTER INSERT OR DELETE OR UPDATE OF login, person_id ON github_accounts FOR EACH ROW EXECUTE FUNCTION github_keep_login();\n\nCREATE TRIGGER github_keep_site AFTER INSERT OR DELETE OR UPDATE OF active_installation_id, address ON github_registered_apps FOR EACH ROW EXECUTE FUNCTION github_keep_site();\n	2026-12-30 14:55:50.284698+00
66	slack	6	0006_slack_drop_notification_triggers.sql	65ffee1725d88ead385ddb7745be4629903f9b7dd7c1d5cea51542c0affe47c8	CREATE FUNCTION slack_drop_deliveries() RETURNS trigger\n    LANGUAGE plpgsql\n    AS $$\nBEGIN\n DELETE FROM notification_deliveries WHERE person_id=OLD.person_id AND provider='slack';\n RETURN OLD;\nEND $$;\n\nCREATE FUNCTION slack_keep_notification_account() RETURNS trigger\n    LANGUAGE plpgsql\n    AS $$\nBEGIN\n IF TG_OP<>'INSERT' THEN\n  DELETE FROM notification_accounts WHERE person_id=OLD.person_id AND provider='slack';\n END IF;\n IF TG_OP<>'DELETE' AND NEW.notify THEN\n  INSERT INTO notification_accounts(person_id,provider) VALUES (NEW.person_id,'slack') ON CONFLICT DO NOTHING;\n END IF;\n RETURN NULL;\nEND $$;\n\nCREATE TRIGGER slack_drop_deliveries AFTER DELETE ON slack_account_links FOR EACH ROW EXECUTE FUNCTION slack_drop_deliveries();\n\nCREATE TRIGGER slack_keep_notification_account AFTER INSERT OR DELETE OR UPDATE OF notify, person_id ON slack_account_links FOR EACH ROW EXECUTE FUNCTION slack_keep_notification_account();\n	2026-12-30 14:55:50.284698+00
67	core	57	0057_items_via_conversation.sql	c80f848c451d68bae60ad1ace03d49d79f23c78aa471b4cb304b993850122b65	ALTER TABLE pilot_counts DROP CONSTRAINT pilot_counts_topic_check;\nUPDATE pilot_counts SET topic='chat:'||substr(topic,14) WHERE topic LIKE 'conversation:_%';\nALTER TABLE pilot_counts ADD CONSTRAINT pilot_counts_topic_check CHECK (((topic = ANY (ARRAY['request'::text, 'suggestion'::text])) OR (topic ~~ 'chat:_%'::text)));\n\nUPDATE item_comments SET via='chat:'||substr(via,14) WHERE via LIKE 'conversation:_%';\nALTER TABLE item_activities DROP CONSTRAINT item_activities_via_check;\nUPDATE item_activities SET via='chat:'||substr(via,14) WHERE via LIKE 'conversation:_%';\nALTER TABLE item_activities ADD CONSTRAINT item_activities_via_check CHECK (((via = ANY (ARRAY[''::text, 'pilot'::text, 'merge'::text, 'import'::text, 'mention'::text, 'restore'::text])) OR (via ~~ 'app:_%'::text) OR (via ~~ 'chat:_%'::text)));\n	2026-12-30 14:55:50.284698+00
68	core	58	0058_codehosts_sealed_columns.sql	848790d7a9debf5434dd9f6b6e2c794d6156d9e8d099421b6eb1433df10d5ff8	CREATE OR REPLACE FUNCTION keep_app_host() RETURNS trigger\n    LANGUAGE plpgsql\n    AS $$\nBEGIN\n UPDATE code_hosts SET address=NEW.address WHERE app AND kind=NEW.kind;\n IF NOT FOUND THEN\n  INSERT INTO code_hosts(id,kind,name,address,login,encrypted_token,encrypted_secret,app)\n  VALUES (gen_random_uuid(),NEW.kind,NEW.name,NEW.address,'','\\x','\\x',true);\n END IF;\n RETURN NULL;\nEND $$;\n\nALTER TABLE code_host_accounts RENAME COLUMN sealed_token TO encrypted_token;\nALTER TABLE code_hosts RENAME COLUMN sealed_secret TO encrypted_secret;\nALTER TABLE code_hosts RENAME COLUMN sealed_token TO encrypted_token;\n	2026-12-30 14:55:50.284698+00
71	core	59	0059_items_created_at.sql	5166ac6e47247955f2cc4f7730d05261b2ee1f4a7c4105a4e01d241df80e53ef	ALTER INDEX seen_changes_created_at RENAME TO seen_changes_at;\nALTER INDEX item_activities_created_at RENAME TO item_activities_at;\nALTER TABLE seen_changes RENAME COLUMN created_at TO at;\nALTER TABLE pilot_tool_calls RENAME COLUMN created_at TO at;\nALTER TABLE item_code_links RENAME COLUMN created_at TO at;\nALTER TABLE item_activities RENAME COLUMN created_at TO at;\nALTER TABLE integration_errors RENAME COLUMN created_at TO at;\nALTER TABLE instance_history RENAME COLUMN created_at TO at;\nALTER TABLE comment_reactions RENAME COLUMN created_at TO at;\nALTER TABLE admin_notices RENAME COLUMN created_at TO at;\n	2026-12-30 14:55:50.284698+00
72	core	60	0060_codehosts_apps_logins.sql	3c451b399f1481d43f3cd69b8352f988baf2a0d95424f6b8774e432e718efbee	UPDATE schema_history SET down=regexp_replace(regexp_replace(down,\n '\\mcode_host_apps\\M','code_host_sites','g'),'\\mcode_host_logins\\M','code_host_people','g');\nUPDATE schema_detached SET on_table='code_host_sites' WHERE on_table='code_host_apps';\nUPDATE schema_detached SET on_table='code_host_people' WHERE on_table='code_host_logins';\nUPDATE schema_detached SET definition=regexp_replace(regexp_replace(definition,\n '\\mcode_host_apps\\M','code_host_sites','g'),'\\mcode_host_logins\\M','code_host_people','g');\n\nALTER TABLE code_host_logins RENAME CONSTRAINT code_host_logins_site_fkey TO code_host_people_site_fkey;\nALTER TABLE code_host_logins RENAME CONSTRAINT code_host_logins_person_id_fkey TO code_host_people_person_id_fkey;\nALTER TABLE code_host_logins RENAME CONSTRAINT code_host_logins_pkey TO code_host_people_pkey;\nALTER TABLE code_host_logins RENAME TO code_host_people;\nALTER TABLE code_host_apps RENAME CONSTRAINT code_host_apps_installation_id_check TO code_host_sites_installation_id_check;\nALTER TABLE code_host_apps RENAME CONSTRAINT code_host_apps_pkey TO code_host_sites_pkey;\nALTER TABLE code_host_apps RENAME TO code_host_sites;\n	2026-12-30 14:55:50.284698+00
73	core	61	0061_items_person_id_columns.sql	8ed0acbca29a10cb599221ebfa810c6aa446a6145b1a3dd625ff121169b9f10f	CREATE OR REPLACE FUNCTION blocker_changed() RETURNS trigger\n    LANGUAGE plpgsql\n    AS $$\nBEGIN\n PERFORM note_blocked(r.target_id,NEW.actor) FROM (SELECT target_id FROM item_relations WHERE source_id=NEW.item_id AND kind='blocks' ORDER BY target_id) r;\n RETURN NULL;\nEND $$;\nCREATE OR REPLACE FUNCTION find_mentions() RETURNS trigger\n    LANGUAGE plpgsql\n    AS $$\nBEGIN\n IF NEW.field IN ('comment','comment edited') THEN RETURN NEW; END IF;\n IF NEW.field<>'description' THEN\n  NEW.mentions := '{}';\n  RETURN NEW;\n END IF;\n NEW.mentions := text_mentions(NEW.item_id,NEW.actor,NEW.new_value,\n  CASE WHEN TG_OP='UPDATE' THEN OLD.new_value ELSE coalesce(NEW.old_value,'') END,\n  CASE WHEN TG_OP='UPDATE' THEN OLD.mentions ELSE '{}' END);\n RETURN NEW;\nEND\n$$;\nCREATE OR REPLACE FUNCTION note_blocked(item uuid, who uuid) RETURNS void\n    LANGUAGE plpgsql\n    AS $$\nDECLARE is_now boolean; is_open boolean;\nBEGIN\n -- Two blockers that are completed at the same time must not both see the other one open.\n PERFORM 1 FROM work_items WHERE id=item FOR NO KEY UPDATE;\n is_now := is_blocked(item);\n UPDATE work_items w SET blocked=is_now FROM project_states s,projects p WHERE w.id=item AND s.id=w.state_id AND p.id=w.project_id AND w.blocked<>is_now\n  RETURNING w.archived_at IS NULL AND p.archived_at IS NULL AND s.state_group NOT IN ('completed','cancelled') INTO is_open;\n IF is_open THEN\n  INSERT INTO item_activities(item_id,actor,field,old_value,new_value)\n   VALUES(item,who,'blocked',CASE WHEN is_now THEN 'unblocked' ELSE 'blocked' END,CASE WHEN is_now THEN 'blocked' ELSE 'unblocked' END);\n END IF;\nEND $$;\nCREATE OR REPLACE FUNCTION webhook_reads(hook webhooks, project uuid) RETURNS boolean\n    LANGUAGE sql STABLE\n    AS $$\n SELECT EXISTS(SELECT 1 FROM people p WHERE p.id=hook.owner AND p.active) AND project_can(project,hook.owner,'project.read')\n  AND EXISTS(SELECT 1 FROM projects p WHERE p.id=project)\n  AND (hook.all_projects OR EXISTS(SELECT 1 FROM webhook_projects w WHERE w.webhook_id=hook.id AND w.project_id=project))\n$$;\n\nALTER INDEX oauth_apps_owner_id RENAME TO oauth_apps_owner;\nALTER TABLE wiki_draft_people RENAME CONSTRAINT wiki_draft_people_person_id_fkey TO wiki_draft_people_person_fkey;\nALTER TABLE wiki_draft_people RENAME COLUMN person_id TO person;\nALTER TABLE inbox_queue RENAME CONSTRAINT inbox_queue_recipient_id_fkey TO inbox_queue_recipient_fkey;\nALTER TABLE inbox_queue RENAME COLUMN recipient_id TO recipient;\nALTER TABLE inbox_entries RENAME CONSTRAINT inbox_entries_recipient_id_fkey TO inbox_entries_recipient_fkey;\nALTER TABLE inbox_entries RENAME COLUMN recipient_id TO recipient;\nALTER TABLE webhooks RENAME CONSTRAINT webhooks_owner_id_fkey TO webhooks_owner_fkey;\nALTER TABLE webhooks RENAME COLUMN owner_id TO owner;\nALTER TABLE oauth_apps RENAME CONSTRAINT oauth_apps_owner_id_fkey TO oauth_apps_owner_fkey;\nALTER TABLE oauth_apps RENAME COLUMN owner_id TO owner;\nALTER TABLE item_comments RENAME CONSTRAINT item_comments_author_id_fkey TO item_comments_author_fkey;\nALTER TABLE item_comments RENAME COLUMN author_id TO author;\nALTER TABLE item_activities RENAME CONSTRAINT item_activities_actor_id_fkey TO item_activities_actor_fkey;\nALTER TABLE item_activities RENAME COLUMN actor_id TO actor;\n	2026-12-30 14:55:50.284698+00
76	core	62	0062_projects_one_project_can.sql	db4b04692dcda4f140f0dbbd1b39088b2784a5e5948411e9461e195a47bece59	CREATE OR REPLACE FUNCTION project_can(project uuid, actor uuid, wanted text) RETURNS boolean\n    LANGUAGE sql STABLE\n    AS $$\n SELECT EXISTS(SELECT 1 FROM projects p JOIN person_roles m ON m.person_id=actor\n  WHERE p.id=project AND (p.archived_at IS NULL OR wanted='project.read') AND (\n   EXISTS(SELECT 1 FROM role_permissions r WHERE r.kind=m.role_kind AND r.role=m.role AND r.permission IN ('*',wanted))\n   OR EXISTS(SELECT 1 FROM project_members pm JOIN role_permissions r ON r.kind='project' AND r.role=pm.role AND r.permission=wanted\n    WHERE pm.project_id=p.id AND pm.person_id=actor)))\n OR EXISTS(SELECT 1 FROM bots b JOIN project_members pm ON pm.person_id=b.person_id AND pm.project_id=project\n  JOIN projects p ON p.id=pm.project_id AND (p.archived_at IS NULL OR wanted='project.read')\n  JOIN role_permissions r ON r.kind='project' AND r.role=pm.role AND r.permission=wanted\n  WHERE b.person_id=actor AND b.enabled AND b.retired_at IS NULL)\n$$;\n\nCREATE OR REPLACE FUNCTION project_allows(project uuid, actor uuid, wanted text) RETURNS boolean\n    LANGUAGE sql STABLE\n    AS $$\n SELECT EXISTS(SELECT 1 FROM projects p JOIN person_roles m ON m.person_id=actor\n  WHERE p.id=project AND (\n   EXISTS(SELECT 1 FROM role_permissions r WHERE r.kind='instance' AND r.role=m.role AND r.permission IN ('*',wanted))\n   OR EXISTS(SELECT 1 FROM project_members pm JOIN role_permissions r ON r.kind='project' AND r.role=pm.role AND r.permission=wanted\n    WHERE pm.project_id=p.id AND pm.person_id=actor)))\n OR EXISTS(SELECT 1 FROM bots b JOIN project_members pm ON pm.person_id=b.person_id AND pm.project_id=project\n  JOIN role_permissions r ON r.kind='project' AND r.role=pm.role AND r.permission=wanted\n  WHERE b.person_id=actor AND b.enabled AND b.retired_at IS NULL)\n$$;\n\nCREATE OR REPLACE FUNCTION file_usable(person uuid, file uuid) RETURNS boolean\n    LANGUAGE sql STABLE\n    AS $$\n SELECT EXISTS(SELECT 1 FROM files f WHERE f.id=file AND f.uploaded_by=person AND NOT file_linked(f.id))\n  OR EXISTS(SELECT 1 FROM item_attachments a JOIN work_items w ON w.id=a.item_id\n   WHERE a.id=file AND a.deleted_at IS NULL AND (NOT a.draft OR a.uploaded_by=person) AND project_can(w.project_id,person,'project.read'))\n  OR EXISTS(SELECT 1 FROM wiki_files x WHERE x.id=file AND (x.page_id IS NULL AND x.uploaded_by=person\n   OR can(person,'wiki.read') AND EXISTS(SELECT 1 FROM wiki_pages w WHERE w.id=x.page_id AND w.deleted_at IS NULL AND (w.private_to IS NULL OR w.private_to=person))))\n  OR EXISTS(SELECT 1 FROM pilot_session_files x JOIN pilot_sessions c ON c.id=x.session_id WHERE x.id=file AND c.person_id=person)\n$$;\n\nCREATE OR REPLACE FUNCTION text_mentions(item uuid, actor uuid, body text, before text, kept uuid[]) RETURNS uuid[]\n    LANGUAGE sql STABLE\n    AS $$\n SELECT CASE WHEN strpos(body,'](person:')=0 THEN '{}'::uuid[] ELSE ARRAY(\n  SELECT u.id FROM work_items w JOIN projects p ON p.id=w.project_id\n  CROSS JOIN person_roles m JOIN people u ON u.id=m.person_id AND u.active\n  WHERE w.id=item AND u.id=ANY(mentioned(body)) AND u.id<>actor\n   AND (u.id<>ALL(mentioned(before)) OR u.id=ANY(kept))\n   AND (NOT u.machine OR u.kind='bot' AND NOT EXISTS(SELECT 1 FROM people a WHERE a.id=actor AND a.machine))\n   AND project_can(p.id,u.id,'project.read')) END\n$$;\n\nCREATE OR REPLACE FUNCTION webhook_reads(hook webhooks, project uuid) RETURNS boolean\n    LANGUAGE sql STABLE\n    AS $$\n SELECT EXISTS(SELECT 1 FROM people p WHERE p.id=hook.owner_id AND p.active) AND project_can(project,hook.owner_id,'project.read')\n  AND EXISTS(SELECT 1 FROM projects p WHERE p.id=project)\n  AND (hook.all_projects OR EXISTS(SELECT 1 FROM webhook_projects w WHERE w.webhook_id=hook.id AND w.project_id=project))\n$$;\n\nDROP FUNCTION project_can(uuid,uuid,text,boolean);\n	2026-12-30 14:55:50.284698+00
77	core	63	0063_people_person_roles.sql	76ee922889f56f1b7465be3fcf4b145c619fb26ffc6d6d2e8523324ab9d401ef	UPDATE schema_history SET down=regexp_replace(down,'\\mperson_roles\\M','members','g');\nUPDATE schema_detached SET on_table='members' WHERE on_table='person_roles';\nUPDATE schema_detached SET definition=regexp_replace(definition,'\\mperson_roles\\M','members','g');\n\nCREATE OR REPLACE FUNCTION can(actor uuid, wanted text) RETURNS boolean\n    LANGUAGE sql STABLE\n    AS $$\n SELECT EXISTS(SELECT 1 FROM members m JOIN role_permissions r ON r.kind=m.role_kind AND r.role=m.role\n  WHERE m.person_id=actor AND r.permission IN ('*',wanted))\n$$;\n\nCREATE OR REPLACE FUNCTION connection_can(connection uuid, actor uuid) RETURNS boolean\n    LANGUAGE sql STABLE\n    AS $$\n SELECT EXISTS(SELECT 1 FROM pilot_connections c JOIN members m ON m.person_id=actor\n  WHERE c.id=connection AND (can(actor,'*')\n   OR EXISTS(SELECT 1 FROM pilot_connection_access a WHERE a.connection_id=c.id AND (a.role=m.role OR a.person_id=actor))))\n$$;\n\nCREATE OR REPLACE FUNCTION connection_tool_can(connection uuid, tool text, actor uuid) RETURNS boolean\n    LANGUAGE sql STABLE\n    AS $$\n SELECT EXISTS(SELECT 1 FROM pilot_connections c JOIN members m ON m.person_id=actor\n  WHERE c.id=connection AND c.enabled AND connection_can(c.id,actor)\n   AND EXISTS(SELECT 1 FROM jsonb_array_elements(c.tools) t WHERE t->>'name'=connection_tool_can.tool AND (t->>'on')::boolean)\n   AND (can(actor,'*')\n    OR NOT EXISTS(SELECT 1 FROM pilot_connection_tool_access a WHERE a.connection_id=c.id AND a.tool=connection_tool_can.tool)\n    OR EXISTS(SELECT 1 FROM pilot_connection_tool_access a WHERE a.connection_id=c.id AND a.tool=connection_tool_can.tool AND a.role=m.role)))\n$$;\n\nCREATE OR REPLACE FUNCTION must_link(provider uuid, person uuid) RETURNS boolean\n    LANGUAGE sql STABLE\n    AS $$SELECT EXISTS(SELECT 1 FROM sign_in_providers o JOIN members m ON m.person_id=person\n WHERE o.id=provider AND o.enabled AND m.role<>'root' AND m.role=ANY(o.required_roles))$$;\n\nCREATE OR REPLACE FUNCTION project_can(project uuid, actor uuid, wanted text, even_archived boolean) RETURNS boolean\n    LANGUAGE sql STABLE\n    AS $$\n SELECT EXISTS(SELECT 1 FROM projects p JOIN members m ON m.person_id=actor\n  WHERE p.id=project AND (even_archived OR p.archived_at IS NULL OR wanted='project.read') AND (\n   EXISTS(SELECT 1 FROM role_permissions r WHERE r.kind=m.role_kind AND r.role=m.role AND r.permission IN ('*',wanted))\n   OR EXISTS(SELECT 1 FROM project_members pm JOIN role_permissions r ON r.kind='project' AND r.role=pm.role AND r.permission=wanted\n    WHERE pm.project_id=p.id AND pm.person_id=actor)))\n OR EXISTS(SELECT 1 FROM bots b JOIN project_members pm ON pm.person_id=b.person_id AND pm.project_id=project\n  JOIN projects p ON p.id=pm.project_id AND (even_archived OR p.archived_at IS NULL OR wanted='project.read')\n  JOIN role_permissions r ON r.kind='project' AND r.role=pm.role AND r.permission=wanted\n  WHERE b.person_id=actor AND b.enabled AND b.retired_at IS NULL)\n$$;\n\nCREATE OR REPLACE FUNCTION text_mentions(item uuid, actor uuid, body text, before text, kept uuid[]) RETURNS uuid[]\n    LANGUAGE sql STABLE\n    AS $$\n SELECT CASE WHEN strpos(body,'](person:')=0 THEN '{}'::uuid[] ELSE ARRAY(\n  SELECT u.id FROM work_items w JOIN projects p ON p.id=w.project_id\n  CROSS JOIN members m JOIN people u ON u.id=m.person_id AND u.active\n  WHERE w.id=item AND u.id=ANY(mentioned(body)) AND u.id<>actor\n   AND (u.id<>ALL(mentioned(before)) OR u.id=ANY(kept))\n   AND (NOT u.machine OR u.kind='bot' AND NOT EXISTS(SELECT 1 FROM people a WHERE a.id=actor AND a.machine))\n   AND project_can(p.id,u.id,'project.read',false)) END\n$$;\n\nALTER INDEX person_roles_machine_role RENAME TO members_machine_role;\nALTER TABLE person_roles RENAME CONSTRAINT person_roles_role TO members_role;\nALTER TABLE person_roles RENAME CONSTRAINT person_roles_provider_id_fkey TO members_provider_id_fkey;\nALTER TABLE person_roles RENAME CONSTRAINT person_roles_person_id_fkey TO members_person_id_fkey;\nALTER TABLE person_roles RENAME CONSTRAINT person_roles_pkey TO members_pkey;\nALTER TABLE person_roles RENAME TO members;\n	2026-12-30 14:55:50.284698+00
78	core	64	0064_notifications_channels.sql	060d1bfc4b59c0aa1bf100c1cd57df505fa4a7950151e45d3d843a03dd475171	UPDATE schema_history SET down=regexp_replace(regexp_replace(down,\n '\\mnotification_channels\\M','notification_providers','g'),'\\mnotification_channel_settings\\M','notification_places','g');\nUPDATE schema_detached SET on_table='notification_providers' WHERE on_table='notification_channels';\nUPDATE schema_detached SET on_table='notification_places' WHERE on_table='notification_channel_settings';\nUPDATE schema_detached SET definition=regexp_replace(regexp_replace(definition,\n '\\mnotification_channels\\M','notification_providers','g'),'\\mnotification_channel_settings\\M','notification_places','g');\n\nALTER SEQUENCE notification_channel_settings_id_seq RENAME TO notification_places_id_seq;\nALTER TABLE notification_channel_settings RENAME CONSTRAINT notification_channel_settings_provider_fkey TO notification_places_provider_fkey;\nALTER TABLE notification_channel_settings RENAME CONSTRAINT notification_channel_settings_person_id_fkey TO notification_places_person_id_fkey;\nALTER TABLE notification_channel_settings RENAME CONSTRAINT notification_channel_settings_person_id_provider_key TO notification_places_person_id_provider_key;\nALTER TABLE notification_channel_settings RENAME CONSTRAINT notification_channel_settings_pkey TO notification_places_pkey;\nALTER TABLE notification_channel_settings RENAME TO notification_places;\nALTER TABLE notification_channels RENAME CONSTRAINT notification_channels_pkey TO notification_providers_pkey;\nALTER TABLE notification_channels RENAME TO notification_providers;\n	2026-12-30 14:55:50.284698+00
\.


--
-- Data for Name: seen_changes; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.seen_changes (person_id, activity_id, created_at) FROM stdin;
\.


--
-- Data for Name: sign_in_attempts; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.sign_in_attempts (key, count, until) FROM stdin;
\.


--
-- Data for Name: sign_in_identities; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.sign_in_identities (issuer, subject, person_id, account) FROM stdin;
\.


--
-- Data for Name: sign_in_pauses; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.sign_in_pauses (id, kind, person_id, provider_id, data, paused_at) FROM stdin;
\.


--
-- Data for Name: sign_in_providers; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.sign_in_providers (id, kind, name, issuer, client_id, sealed_secret, scopes, roles_path, enabled, create_people, only_from, sync_roles, sync_name, required_roles, sign_out_there, follow_session) FROM stdin;
\.


--
-- Data for Name: sign_in_roles; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.sign_in_roles (provider_id, value, role, "position") FROM stdin;
\.


--
-- Data for Name: sign_in_steps; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.sign_in_steps (token_hash, person_id, expires_at) FROM stdin;
\.


--
-- Data for Name: slack_account_challenges; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.slack_account_challenges (one, person_id, team_id, slack_user_id, code_hash, expires_at, requested_at) FROM stdin;
\.


--
-- Data for Name: slack_account_links; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.slack_account_links (one, person_id, team_id, slack_user_id, notify) FROM stdin;
\.


--
-- Data for Name: slack_app_configurations; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.slack_app_configurations (one, sealed_access_token, sealed_refresh_token, expires_at) FROM stdin;
\.


--
-- Data for Name: slack_app_names; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.slack_app_names (one, name, command, applied_command, icon) FROM stdin;
\.


--
-- Data for Name: slack_comment_messages; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.slack_comment_messages (comment_id, one, team_id, channel_id, message_ts, thread_ts) FROM stdin;
\.


--
-- Data for Name: slack_files; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.slack_files (id, one, item_id, comment_id, actor_id, file_id, attempts, due_at) FROM stdin;
\.


--
-- Data for Name: slack_install_states; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.slack_install_states (person_id, config_id, state_hash, expires_at) FROM stdin;
\.


--
-- Data for Name: slack_item_action_receipts; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.slack_item_action_receipts (one, team_id, view_id) FROM stdin;
\.


--
-- Data for Name: slack_item_messages; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.slack_item_messages (person_id, item_id, slack_user_id, channel, ts, posted_at, activity_ids) FROM stdin;
\.


--
-- Data for Name: slack_pending_apps; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.slack_pending_apps (one, config_id, app_id, client_id, sealed_client_secret, sealed_signing_secret, team_id, team_name, bot_id, sealed_token) FROM stdin;
\.


--
-- Data for Name: slack_sign_in_configs; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.slack_sign_in_configs (one, config_id, team_id, client_id, sealed_client_secret) FROM stdin;
\.


--
-- Data for Name: slack_sign_in_states; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.slack_sign_in_states (one, person_id, config_id, team_id, state_hash, nonce, expires_at, expected_slack_user_id) FROM stdin;
\.


--
-- Data for Name: slack_workspace_connections; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.slack_workspace_connections (one, team_id, team_name, bot_id, sealed_token, verified_at, sealed_signing_secret, disconnected_at) FROM stdin;
\.


--
-- Data for Name: two_step_challenges; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.two_step_challenges (person_id, kind, data, created_at, expires_at) FROM stdin;
\.


--
-- Data for Name: two_steps; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.two_steps (person_id, sealed_secret, confirmed, last_step, recovery, email, prefer) FROM stdin;
\.


--
-- Data for Name: webhook_deliveries; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.webhook_deliveries (id, webhook_id, activity_id, event, created_at, due_at, attempts, status, problem, sent_at) FROM stdin;
\.


--
-- Data for Name: webhook_projects; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.webhook_projects (webhook_id, project_id) FROM stdin;
\.


--
-- Data for Name: webhooks; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.webhooks (id, owner_id, name, url, sealed_secret, events, texts, enabled, all_projects, stopped, failing_since, created_at) FROM stdin;
\.


--
-- Data for Name: wiki_draft_people; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.wiki_draft_people (draft, client, person_id, place, seen_at) FROM stdin;
\.


--
-- Data for Name: wiki_draft_steps; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.wiki_draft_steps (id, draft, data) FROM stdin;
\.


--
-- Data for Name: wiki_drafts; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.wiki_drafts (id, page_id, revision, published) FROM stdin;
\.


--
-- Data for Name: wiki_files; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.wiki_files (id, page_id, uploaded_by, created_at, version_of, version) FROM stdin;
\.


--
-- Data for Name: wiki_pages; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.wiki_pages (id, parent_id, title, body, revision, updated_by, updated_at, deleted_at, deleted_by, private_to, created_by) FROM stdin;
\.


--
-- Data for Name: wiki_versions; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.wiki_versions (page_id, revision, title, body, edited_by, edited_at, private_to) FROM stdin;
\.


--
-- Data for Name: work_items; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.work_items (id, project_id, number, title, state_id, created_by, completed_at, module_id, cycle_id, description, priority, snoozed_until, start_date, due_date, created_at, updated_at, archived_at, rank, blocked, closed_at) FROM stdin;
\.


--
-- Data for Name: workflow_label_defaults; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.workflow_label_defaults (default_key, name, color, icon, "position") FROM stdin;
triage	Triage	#9333ea	inbox	0
blocked	Blocked	#dc2626	ban	1
on_hold	On Hold	#ea580c	pause	2
needs_information	Needs Information	#2563eb	question	3
duplicate	Duplicate	#64748b	copy	5
features	Features	#2563eb	star	6
bug	Bug	#dc2626	bug	7
improvements	Improvements	#16a34a	flag	8
parked	Parked	#0d9488	moon	4
\.


--
-- Data for Name: workspace_logos; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.workspace_logos (name, image, type, uploaded_at) FROM stdin;
\.


--
-- Name: admin_notices_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.admin_notices_id_seq', 1, false);


--
-- Name: ai_usage_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.ai_usage_id_seq', 1, false);


--
-- Name: code_host_objects_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.code_host_objects_id_seq', 1, false);


--
-- Name: external_conversation_objects_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.external_conversation_objects_id_seq', 1, false);


--
-- Name: instance_history_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.instance_history_id_seq', 1, false);


--
-- Name: item_activities_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.item_activities_id_seq', 1, false);


--
-- Name: item_text_versions_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.item_text_versions_id_seq', 1, false);


--
-- Name: notification_channel_settings_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.notification_channel_settings_id_seq', 5, true);


--
-- Name: notification_queue_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.notification_queue_id_seq', 1, false);


--
-- Name: pilot_messages_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.pilot_messages_id_seq', 1, false);


--
-- Name: pilot_ratings_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.pilot_ratings_id_seq', 1, false);


--
-- Name: pilot_requests_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.pilot_requests_id_seq', 1, false);


--
-- Name: pilot_tool_calls_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.pilot_tool_calls_id_seq', 1, false);


--
-- Name: reminder_runs_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.reminder_runs_id_seq', 1, false);


--
-- Name: schema_history_seq_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.schema_history_seq_seq', 78, true);


--
-- Name: sign_in_pauses_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.sign_in_pauses_id_seq', 1, false);


--
-- Name: slack_files_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.slack_files_id_seq', 1, false);


--
-- Name: wiki_draft_steps_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.wiki_draft_steps_id_seq', 1, false);


--
-- Name: account_keys account_keys_person_id_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.account_keys
    ADD CONSTRAINT account_keys_person_id_key UNIQUE (person_id);


--
-- Name: account_keys account_keys_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.account_keys
    ADD CONSTRAINT account_keys_pkey PRIMARY KEY (id);


--
-- Name: admin_notices admin_notices_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.admin_notices
    ADD CONSTRAINT admin_notices_pkey PRIMARY KEY (id);


--
-- Name: ai_account_models ai_account_models_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.ai_account_models
    ADD CONSTRAINT ai_account_models_pkey PRIMARY KEY (account_id, model_id);


--
-- Name: ai_accounts ai_accounts_name_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.ai_accounts
    ADD CONSTRAINT ai_accounts_name_key UNIQUE (provider, name);


--
-- Name: ai_accounts ai_accounts_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.ai_accounts
    ADD CONSTRAINT ai_accounts_pkey PRIMARY KEY (id);


--
-- Name: ai_models ai_models_model_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.ai_models
    ADD CONSTRAINT ai_models_model_key UNIQUE (provider, model);


--
-- Name: ai_models ai_models_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.ai_models
    ADD CONSTRAINT ai_models_pkey PRIMARY KEY (id);


--
-- Name: ai_usage ai_usage_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.ai_usage
    ADD CONSTRAINT ai_usage_pkey PRIMARY KEY (id);


--
-- Name: background_work background_work_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.background_work
    ADD CONSTRAINT background_work_pkey PRIMARY KEY (name);


--
-- Name: backup_runs backup_runs_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.backup_runs
    ADD CONSTRAINT backup_runs_pkey PRIMARY KEY (kind);


--
-- Name: backup_settings backup_settings_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.backup_settings
    ADD CONSTRAINT backup_settings_pkey PRIMARY KEY (one);


--
-- Name: backup_storages backup_storages_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.backup_storages
    ADD CONSTRAINT backup_storages_pkey PRIMARY KEY (purpose);


--
-- Name: bots bots_person_id_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.bots
    ADD CONSTRAINT bots_person_id_key UNIQUE (person_id);


--
-- Name: bots bots_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.bots
    ADD CONSTRAINT bots_pkey PRIMARY KEY (id);


--
-- Name: browser_notification_windows browser_notification_windows_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.browser_notification_windows
    ADD CONSTRAINT browser_notification_windows_pkey PRIMARY KEY (person_id);


--
-- Name: calendar_links calendar_links_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.calendar_links
    ADD CONSTRAINT calendar_links_pkey PRIMARY KEY (person_id);


--
-- Name: calendar_links calendar_links_token_hash_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.calendar_links
    ADD CONSTRAINT calendar_links_token_hash_key UNIQUE (token_hash);


--
-- Name: code_host_accounts code_host_accounts_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.code_host_accounts
    ADD CONSTRAINT code_host_accounts_pkey PRIMARY KEY (host_id, person_id);


--
-- Name: code_host_apps code_host_apps_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.code_host_apps
    ADD CONSTRAINT code_host_apps_pkey PRIMARY KEY (kind);


--
-- Name: code_host_deliveries code_host_deliveries_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.code_host_deliveries
    ADD CONSTRAINT code_host_deliveries_pkey PRIMARY KEY (host_id, delivery);


--
-- Name: code_host_logins code_host_logins_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.code_host_logins
    ADD CONSTRAINT code_host_logins_pkey PRIMARY KEY (site, person_id);


--
-- Name: code_host_objects code_host_objects_host_repository_id_kind_ref_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.code_host_objects
    ADD CONSTRAINT code_host_objects_host_repository_id_kind_ref_key UNIQUE (host, repository_id, kind, ref);


--
-- Name: code_host_objects code_host_objects_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.code_host_objects
    ADD CONSTRAINT code_host_objects_pkey PRIMARY KEY (id);


--
-- Name: code_host_repositories code_host_repositories_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.code_host_repositories
    ADD CONSTRAINT code_host_repositories_pkey PRIMARY KEY (host_id, repository_id);


--
-- Name: code_hosts code_hosts_address_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.code_hosts
    ADD CONSTRAINT code_hosts_address_key UNIQUE (address);


--
-- Name: code_hosts code_hosts_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.code_hosts
    ADD CONSTRAINT code_hosts_pkey PRIMARY KEY (id);


--
-- Name: comment_reactions comment_reactions_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.comment_reactions
    ADD CONSTRAINT comment_reactions_pkey PRIMARY KEY (comment_id, person_id, emoji);


--
-- Name: cycles cycles_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.cycles
    ADD CONSTRAINT cycles_pkey PRIMARY KEY (id);


--
-- Name: cycles cycles_project_id_id_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.cycles
    ADD CONSTRAINT cycles_project_id_id_key UNIQUE (project_id, id);


--
-- Name: cycles cycles_project_id_name_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.cycles
    ADD CONSTRAINT cycles_project_id_name_key UNIQUE (project_id, name);


--
-- Name: delivery_settings delivery_settings_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.delivery_settings
    ADD CONSTRAINT delivery_settings_pkey PRIMARY KEY (one);


--
-- Name: discarded_files discarded_files_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.discarded_files
    ADD CONSTRAINT discarded_files_pkey PRIMARY KEY (id);


--
-- Name: external_conversation_objects external_conversation_objects_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.external_conversation_objects
    ADD CONSTRAINT external_conversation_objects_pkey PRIMARY KEY (id);


--
-- Name: external_conversation_objects external_conversation_objects_place_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.external_conversation_objects
    ADD CONSTRAINT external_conversation_objects_place_key UNIQUE (provider, channel, thread, message);


--
-- Name: external_conversation_posts external_conversation_posts_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.external_conversation_posts
    ADD CONSTRAINT external_conversation_posts_pkey PRIMARY KEY (item_id, object_id, activity_id);


--
-- Name: files files_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.files
    ADD CONSTRAINT files_pkey PRIMARY KEY (id);


--
-- Name: github_account_states github_account_states_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.github_account_states
    ADD CONSTRAINT github_account_states_pkey PRIMARY KEY (person_id);


--
-- Name: github_accounts github_accounts_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.github_accounts
    ADD CONSTRAINT github_accounts_pkey PRIMARY KEY (person_id);


--
-- Name: github_app_registration_states github_app_registration_states_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.github_app_registration_states
    ADD CONSTRAINT github_app_registration_states_pkey PRIMARY KEY (one);


--
-- Name: github_deliveries github_deliveries_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.github_deliveries
    ADD CONSTRAINT github_deliveries_pkey PRIMARY KEY (id);


--
-- Name: github_installation_deliveries github_installation_deliveries_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.github_installation_deliveries
    ADD CONSTRAINT github_installation_deliveries_pkey PRIMARY KEY (id);


--
-- Name: github_observed_repositories github_observed_repositories_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.github_observed_repositories
    ADD CONSTRAINT github_observed_repositories_pkey PRIMARY KEY (installation_id, repository_id);


--
-- Name: github_registered_apps github_registered_apps_app_id_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.github_registered_apps
    ADD CONSTRAINT github_registered_apps_app_id_key UNIQUE (app_id);


--
-- Name: github_registered_apps github_registered_apps_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.github_registered_apps
    ADD CONSTRAINT github_registered_apps_pkey PRIMARY KEY (one);


--
-- Name: github_settings github_settings_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.github_settings
    ADD CONSTRAINT github_settings_pkey PRIMARY KEY (one);


--
-- Name: imported_comments imported_comments_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.imported_comments
    ADD CONSTRAINT imported_comments_pkey PRIMARY KEY (item_id, source_id);


--
-- Name: imported_items imported_items_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.imported_items
    ADD CONSTRAINT imported_items_pkey PRIMARY KEY (project_id, source, site, source_key);


--
-- Name: inbox_entries inbox_entries_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.inbox_entries
    ADD CONSTRAINT inbox_entries_pkey PRIMARY KEY (recipient_id, activity_id);


--
-- Name: inbox_queue inbox_queue_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.inbox_queue
    ADD CONSTRAINT inbox_queue_pkey PRIMARY KEY (recipient_id, activity_id);


--
-- Name: instance_history instance_history_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.instance_history
    ADD CONSTRAINT instance_history_pkey PRIMARY KEY (id);


--
-- Name: instance_settings instance_settings_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.instance_settings
    ADD CONSTRAINT instance_settings_pkey PRIMARY KEY (one);


--
-- Name: integration_errors integration_errors_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.integration_errors
    ADD CONSTRAINT integration_errors_pkey PRIMARY KEY (integration);


--
-- Name: item_activities item_activities_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_activities
    ADD CONSTRAINT item_activities_pkey PRIMARY KEY (id);


--
-- Name: item_assignees item_assignees_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_assignees
    ADD CONSTRAINT item_assignees_pkey PRIMARY KEY (item_id, person_id);


--
-- Name: item_attachments item_attachments_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_attachments
    ADD CONSTRAINT item_attachments_pkey PRIMARY KEY (item_id, id);


--
-- Name: item_code_links item_code_links_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_code_links
    ADD CONSTRAINT item_code_links_pkey PRIMARY KEY (item_id, object_id);


--
-- Name: item_comments item_comments_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_comments
    ADD CONSTRAINT item_comments_pkey PRIMARY KEY (id);


--
-- Name: item_external_conversation_links item_external_conversation_links_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_external_conversation_links
    ADD CONSTRAINT item_external_conversation_links_pkey PRIMARY KEY (item_id, object_id);


--
-- Name: item_field_values item_field_values_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_field_values
    ADD CONSTRAINT item_field_values_pkey PRIMARY KEY (item_id, field_id);


--
-- Name: item_former_keys item_former_keys_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_former_keys
    ADD CONSTRAINT item_former_keys_pkey PRIMARY KEY (project_id, number);


--
-- Name: item_imports item_imports_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_imports
    ADD CONSTRAINT item_imports_pkey PRIMARY KEY (id);


--
-- Name: item_labels item_labels_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_labels
    ADD CONSTRAINT item_labels_pkey PRIMARY KEY (item_id, label_id);


--
-- Name: item_links item_links_item_id_url_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_links
    ADD CONSTRAINT item_links_item_id_url_key UNIQUE (item_id, url);


--
-- Name: item_links item_links_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_links
    ADD CONSTRAINT item_links_pkey PRIMARY KEY (id);


--
-- Name: item_merge_rules item_merge_rules_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_merge_rules
    ADD CONSTRAINT item_merge_rules_pkey PRIMARY KEY (item_id);


--
-- Name: item_relations item_relations_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_relations
    ADD CONSTRAINT item_relations_pkey PRIMARY KEY (id);


--
-- Name: item_relations item_relations_source_id_target_id_kind_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_relations
    ADD CONSTRAINT item_relations_source_id_target_id_kind_key UNIQUE (source_id, target_id, kind);


--
-- Name: item_reminders item_reminders_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_reminders
    ADD CONSTRAINT item_reminders_pkey PRIMARY KEY (item_id, person_id, kind, due_on);


--
-- Name: item_templates item_templates_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_templates
    ADD CONSTRAINT item_templates_pkey PRIMARY KEY (id);


--
-- Name: item_templates item_templates_project_id_name_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_templates
    ADD CONSTRAINT item_templates_project_id_name_key UNIQUE (project_id, name);


--
-- Name: item_text_version_files item_text_version_files_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_text_version_files
    ADD CONSTRAINT item_text_version_files_pkey PRIMARY KEY (version_id, file_id);


--
-- Name: item_text_versions item_text_versions_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_text_versions
    ADD CONSTRAINT item_text_versions_pkey PRIMARY KEY (id);


--
-- Name: item_watchers item_watchers_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_watchers
    ADD CONSTRAINT item_watchers_pkey PRIMARY KEY (item_id, person_id);


--
-- Name: labels labels_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.labels
    ADD CONSTRAINT labels_pkey PRIMARY KEY (id);


--
-- Name: labels labels_project_id_default_key_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.labels
    ADD CONSTRAINT labels_project_id_default_key_key UNIQUE (project_id, default_key);


--
-- Name: labels labels_project_id_id_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.labels
    ADD CONSTRAINT labels_project_id_id_key UNIQUE (project_id, id);


--
-- Name: labels labels_project_id_name_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.labels
    ADD CONSTRAINT labels_project_id_name_key UNIQUE (project_id, name);


--
-- Name: live_change_settings live_change_settings_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.live_change_settings
    ADD CONSTRAINT live_change_settings_pkey PRIMARY KEY (person_id);


--
-- Name: missing_backup_files missing_backup_files_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.missing_backup_files
    ADD CONSTRAINT missing_backup_files_pkey PRIMARY KEY (key);


--
-- Name: missing_files missing_files_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.missing_files
    ADD CONSTRAINT missing_files_pkey PRIMARY KEY (id);


--
-- Name: modules modules_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.modules
    ADD CONSTRAINT modules_pkey PRIMARY KEY (id);


--
-- Name: modules modules_project_id_id_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.modules
    ADD CONSTRAINT modules_project_id_id_key UNIQUE (project_id, id);


--
-- Name: modules modules_project_id_name_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.modules
    ADD CONSTRAINT modules_project_id_name_key UNIQUE (project_id, name);


--
-- Name: notification_accounts notification_accounts_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.notification_accounts
    ADD CONSTRAINT notification_accounts_pkey PRIMARY KEY (person_id, provider);


--
-- Name: notification_channel_settings notification_channel_settings_person_id_provider_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.notification_channel_settings
    ADD CONSTRAINT notification_channel_settings_person_id_provider_key UNIQUE NULLS NOT DISTINCT (person_id, provider);


--
-- Name: notification_channel_settings notification_channel_settings_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.notification_channel_settings
    ADD CONSTRAINT notification_channel_settings_pkey PRIMARY KEY (id);


--
-- Name: notification_channels notification_channels_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.notification_channels
    ADD CONSTRAINT notification_channels_pkey PRIMARY KEY (provider);


--
-- Name: notification_deliveries notification_deliveries_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.notification_deliveries
    ADD CONSTRAINT notification_deliveries_pkey PRIMARY KEY (person_id, provider, activity_id);


--
-- Name: notification_queue notification_queue_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.notification_queue
    ADD CONSTRAINT notification_queue_pkey PRIMARY KEY (id);


--
-- Name: notification_rules notification_rules_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.notification_rules
    ADD CONSTRAINT notification_rules_pkey PRIMARY KEY (place_id, "position");


--
-- Name: oauth_apps oauth_apps_machine_id_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.oauth_apps
    ADD CONSTRAINT oauth_apps_machine_id_key UNIQUE (machine_id);


--
-- Name: oauth_apps oauth_apps_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.oauth_apps
    ADD CONSTRAINT oauth_apps_pkey PRIMARY KEY (id);


--
-- Name: oauth_codes oauth_codes_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.oauth_codes
    ADD CONSTRAINT oauth_codes_pkey PRIMARY KEY (code_hash);


--
-- Name: oauth_grants oauth_grants_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.oauth_grants
    ADD CONSTRAINT oauth_grants_pkey PRIMARY KEY (id);


--
-- Name: oauth_secrets oauth_secrets_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.oauth_secrets
    ADD CONSTRAINT oauth_secrets_pkey PRIMARY KEY (hash);


--
-- Name: oauth_tokens oauth_tokens_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.oauth_tokens
    ADD CONSTRAINT oauth_tokens_pkey PRIMARY KEY (token_hash);


--
-- Name: passkeys passkeys_credential_id_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.passkeys
    ADD CONSTRAINT passkeys_credential_id_key UNIQUE (credential_id);


--
-- Name: passkeys passkeys_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.passkeys
    ADD CONSTRAINT passkeys_pkey PRIMARY KEY (id);


--
-- Name: password_links password_links_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.password_links
    ADD CONSTRAINT password_links_pkey PRIMARY KEY (token_hash);


--
-- Name: pending_sign_in_links pending_sign_in_links_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pending_sign_in_links
    ADD CONSTRAINT pending_sign_in_links_pkey PRIMARY KEY (token_hash);


--
-- Name: people people_email_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.people
    ADD CONSTRAINT people_email_key UNIQUE (email);


--
-- Name: people people_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.people
    ADD CONSTRAINT people_pkey PRIMARY KEY (id);


--
-- Name: people people_username_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.people
    ADD CONSTRAINT people_username_key UNIQUE (username);


--
-- Name: person_roles person_roles_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.person_roles
    ADD CONSTRAINT person_roles_pkey PRIMARY KEY (person_id);


--
-- Name: pilot_actions pilot_actions_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_actions
    ADD CONSTRAINT pilot_actions_pkey PRIMARY KEY (id);


--
-- Name: pilot_connection_access pilot_connection_access_connection_id_role_person_id_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_connection_access
    ADD CONSTRAINT pilot_connection_access_connection_id_role_person_id_key UNIQUE NULLS NOT DISTINCT (connection_id, role, person_id);


--
-- Name: pilot_connection_accounts pilot_connection_accounts_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_connection_accounts
    ADD CONSTRAINT pilot_connection_accounts_pkey PRIMARY KEY (connection_id, person_id);


--
-- Name: pilot_connection_projects pilot_connection_projects_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_connection_projects
    ADD CONSTRAINT pilot_connection_projects_pkey PRIMARY KEY (connection_id, project_id);


--
-- Name: pilot_connection_states pilot_connection_states_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_connection_states
    ADD CONSTRAINT pilot_connection_states_pkey PRIMARY KEY (state_hash);


--
-- Name: pilot_connection_tool_access pilot_connection_tool_access_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_connection_tool_access
    ADD CONSTRAINT pilot_connection_tool_access_pkey PRIMARY KEY (connection_id, tool, role);


--
-- Name: pilot_connections pilot_connections_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_connections
    ADD CONSTRAINT pilot_connections_pkey PRIMARY KEY (id);


--
-- Name: pilot_counts pilot_counts_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_counts
    ADD CONSTRAINT pilot_counts_pkey PRIMARY KEY (day, topic, name);


--
-- Name: pilot_memories pilot_memories_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_memories
    ADD CONSTRAINT pilot_memories_pkey PRIMARY KEY (id);


--
-- Name: pilot_messages pilot_messages_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_messages
    ADD CONSTRAINT pilot_messages_pkey PRIMARY KEY (id);


--
-- Name: pilot_project_settings pilot_project_settings_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_project_settings
    ADD CONSTRAINT pilot_project_settings_pkey PRIMARY KEY (project_id);


--
-- Name: pilot_ratings pilot_ratings_message_id_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_ratings
    ADD CONSTRAINT pilot_ratings_message_id_key UNIQUE (message_id);


--
-- Name: pilot_ratings pilot_ratings_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_ratings
    ADD CONSTRAINT pilot_ratings_pkey PRIMARY KEY (id);


--
-- Name: pilot_replies pilot_replies_answer_id_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_replies
    ADD CONSTRAINT pilot_replies_answer_id_key UNIQUE (answer_id);


--
-- Name: pilot_replies pilot_replies_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_replies
    ADD CONSTRAINT pilot_replies_pkey PRIMARY KEY (question_id);


--
-- Name: pilot_replies pilot_replies_request_id_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_replies
    ADD CONSTRAINT pilot_replies_request_id_key UNIQUE (request_id);


--
-- Name: pilot_request_calls pilot_request_calls_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_request_calls
    ADD CONSTRAINT pilot_request_calls_pkey PRIMARY KEY (usage_id);


--
-- Name: pilot_requests pilot_requests_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_requests
    ADD CONSTRAINT pilot_requests_pkey PRIMARY KEY (id);


--
-- Name: pilot_session_files pilot_session_files_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_session_files
    ADD CONSTRAINT pilot_session_files_pkey PRIMARY KEY (session_id, id);


--
-- Name: pilot_session_projects pilot_session_projects_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_session_projects
    ADD CONSTRAINT pilot_session_projects_pkey PRIMARY KEY (session_id, project_id);


--
-- Name: pilot_sessions pilot_sessions_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_sessions
    ADD CONSTRAINT pilot_sessions_pkey PRIMARY KEY (id);


--
-- Name: pilot_settings pilot_settings_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_settings
    ADD CONSTRAINT pilot_settings_pkey PRIMARY KEY (one);


--
-- Name: pilot_task_models pilot_task_models_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_task_models
    ADD CONSTRAINT pilot_task_models_pkey PRIMARY KEY (task, model_id);


--
-- Name: pilot_task_models pilot_task_models_rank_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_task_models
    ADD CONSTRAINT pilot_task_models_rank_key UNIQUE (task, rank);


--
-- Name: pilot_tool_calls pilot_tool_calls_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_tool_calls
    ADD CONSTRAINT pilot_tool_calls_pkey PRIMARY KEY (id);


--
-- Name: project_counters project_counters_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.project_counters
    ADD CONSTRAINT project_counters_pkey PRIMARY KEY (project_id);


--
-- Name: project_field_options project_field_options_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.project_field_options
    ADD CONSTRAINT project_field_options_pkey PRIMARY KEY (id);


--
-- Name: project_fields project_fields_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.project_fields
    ADD CONSTRAINT project_fields_pkey PRIMARY KEY (id);


--
-- Name: project_fields project_fields_project_id_id_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.project_fields
    ADD CONSTRAINT project_fields_project_id_id_key UNIQUE (project_id, id);


--
-- Name: work_items project_item_identity; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.work_items
    ADD CONSTRAINT project_item_identity UNIQUE (project_id, id);


--
-- Name: project_members project_members_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.project_members
    ADD CONSTRAINT project_members_pkey PRIMARY KEY (project_id, person_id);


--
-- Name: project_repositories project_repositories_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.project_repositories
    ADD CONSTRAINT project_repositories_pkey PRIMARY KEY (project_id, host, repository_id);


--
-- Name: project_states project_state_identity; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.project_states
    ADD CONSTRAINT project_state_identity UNIQUE (project_id, id);


--
-- Name: project_states project_states_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.project_states
    ADD CONSTRAINT project_states_pkey PRIMARY KEY (id);


--
-- Name: project_states project_states_project_id_name_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.project_states
    ADD CONSTRAINT project_states_project_id_name_key UNIQUE (project_id, name);


--
-- Name: projects projects_key_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.projects
    ADD CONSTRAINT projects_key_key UNIQUE (key);


--
-- Name: projects projects_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.projects
    ADD CONSTRAINT projects_pkey PRIMARY KEY (id);


--
-- Name: push_devices push_devices_endpoint_hash_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.push_devices
    ADD CONSTRAINT push_devices_endpoint_hash_key UNIQUE (endpoint_hash);


--
-- Name: push_devices push_devices_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.push_devices
    ADD CONSTRAINT push_devices_pkey PRIMARY KEY (grant_id);


--
-- Name: quiet_hours quiet_hours_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.quiet_hours
    ADD CONSTRAINT quiet_hours_pkey PRIMARY KEY (person_id);


--
-- Name: reminder_runs reminder_runs_once; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.reminder_runs
    ADD CONSTRAINT reminder_runs_once UNIQUE (reminder_id, due_at);


--
-- Name: reminder_runs reminder_runs_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.reminder_runs
    ADD CONSTRAINT reminder_runs_pkey PRIMARY KEY (id);


--
-- Name: reminders reminders_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.reminders
    ADD CONSTRAINT reminders_pkey PRIMARY KEY (id);


--
-- Name: role_permissions role_permissions_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.role_permissions
    ADD CONSTRAINT role_permissions_pkey PRIMARY KEY (kind, role, permission);


--
-- Name: roles roles_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.roles
    ADD CONSTRAINT roles_pkey PRIMARY KEY (kind, id);


--
-- Name: saved_view_choices saved_view_choices_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.saved_view_choices
    ADD CONSTRAINT saved_view_choices_pkey PRIMARY KEY (project_id, person_id);


--
-- Name: saved_views saved_views_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.saved_views
    ADD CONSTRAINT saved_views_pkey PRIMARY KEY (id);


--
-- Name: saved_views saved_views_project_id_owner_id_name_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.saved_views
    ADD CONSTRAINT saved_views_project_id_owner_id_name_key UNIQUE (project_id, owner_id, name);


--
-- Name: schema_detached schema_detached_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.schema_detached
    ADD CONSTRAINT schema_detached_pkey PRIMARY KEY (owner, kind, name, on_table);


--
-- Name: schema_history schema_history_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.schema_history
    ADD CONSTRAINT schema_history_pkey PRIMARY KEY (owner, number);


--
-- Name: schema_history schema_history_seq_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.schema_history
    ADD CONSTRAINT schema_history_seq_key UNIQUE (seq);


--
-- Name: seen_changes seen_changes_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.seen_changes
    ADD CONSTRAINT seen_changes_pkey PRIMARY KEY (person_id, activity_id);


--
-- Name: sign_in_attempts sign_in_attempts_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.sign_in_attempts
    ADD CONSTRAINT sign_in_attempts_pkey PRIMARY KEY (key);


--
-- Name: sign_in_identities sign_in_identities_issuer_person_id_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.sign_in_identities
    ADD CONSTRAINT sign_in_identities_issuer_person_id_key UNIQUE (issuer, person_id);


--
-- Name: sign_in_identities sign_in_identities_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.sign_in_identities
    ADD CONSTRAINT sign_in_identities_pkey PRIMARY KEY (issuer, subject);


--
-- Name: sign_in_pauses sign_in_pauses_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.sign_in_pauses
    ADD CONSTRAINT sign_in_pauses_pkey PRIMARY KEY (id);


--
-- Name: sign_in_providers sign_in_providers_issuer_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.sign_in_providers
    ADD CONSTRAINT sign_in_providers_issuer_key UNIQUE (issuer);


--
-- Name: sign_in_providers sign_in_providers_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.sign_in_providers
    ADD CONSTRAINT sign_in_providers_pkey PRIMARY KEY (id);


--
-- Name: sign_in_roles sign_in_roles_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.sign_in_roles
    ADD CONSTRAINT sign_in_roles_pkey PRIMARY KEY (provider_id, value);


--
-- Name: sign_in_steps sign_in_steps_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.sign_in_steps
    ADD CONSTRAINT sign_in_steps_pkey PRIMARY KEY (token_hash);


--
-- Name: slack_account_challenges slack_account_challenges_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.slack_account_challenges
    ADD CONSTRAINT slack_account_challenges_pkey PRIMARY KEY (person_id);


--
-- Name: slack_account_links slack_account_links_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.slack_account_links
    ADD CONSTRAINT slack_account_links_pkey PRIMARY KEY (person_id);


--
-- Name: slack_account_links slack_account_links_team_id_slack_user_id_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.slack_account_links
    ADD CONSTRAINT slack_account_links_team_id_slack_user_id_key UNIQUE (team_id, slack_user_id);


--
-- Name: slack_app_configurations slack_app_configurations_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.slack_app_configurations
    ADD CONSTRAINT slack_app_configurations_pkey PRIMARY KEY (one);


--
-- Name: slack_app_names slack_app_names_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.slack_app_names
    ADD CONSTRAINT slack_app_names_pkey PRIMARY KEY (one);


--
-- Name: slack_comment_messages slack_comment_messages_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.slack_comment_messages
    ADD CONSTRAINT slack_comment_messages_pkey PRIMARY KEY (comment_id, channel_id, message_ts);


--
-- Name: slack_files slack_files_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.slack_files
    ADD CONSTRAINT slack_files_pkey PRIMARY KEY (id);


--
-- Name: slack_install_states slack_install_states_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.slack_install_states
    ADD CONSTRAINT slack_install_states_pkey PRIMARY KEY (person_id);


--
-- Name: slack_item_action_receipts slack_item_action_receipts_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.slack_item_action_receipts
    ADD CONSTRAINT slack_item_action_receipts_pkey PRIMARY KEY (team_id, view_id);


--
-- Name: slack_item_messages slack_item_messages_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.slack_item_messages
    ADD CONSTRAINT slack_item_messages_pkey PRIMARY KEY (person_id, item_id);


--
-- Name: slack_pending_apps slack_pending_apps_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.slack_pending_apps
    ADD CONSTRAINT slack_pending_apps_pkey PRIMARY KEY (one);


--
-- Name: slack_sign_in_configs slack_sign_in_configs_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.slack_sign_in_configs
    ADD CONSTRAINT slack_sign_in_configs_pkey PRIMARY KEY (one);


--
-- Name: slack_sign_in_states slack_sign_in_states_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.slack_sign_in_states
    ADD CONSTRAINT slack_sign_in_states_pkey PRIMARY KEY (person_id);


--
-- Name: slack_workspace_connections slack_workspace_connections_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.slack_workspace_connections
    ADD CONSTRAINT slack_workspace_connections_pkey PRIMARY KEY (one);


--
-- Name: two_step_challenges two_step_challenges_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.two_step_challenges
    ADD CONSTRAINT two_step_challenges_pkey PRIMARY KEY (person_id, kind);


--
-- Name: two_steps two_steps_person_id_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.two_steps
    ADD CONSTRAINT two_steps_person_id_key UNIQUE (person_id);


--
-- Name: webhook_deliveries webhook_deliveries_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.webhook_deliveries
    ADD CONSTRAINT webhook_deliveries_pkey PRIMARY KEY (id);


--
-- Name: webhook_projects webhook_projects_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.webhook_projects
    ADD CONSTRAINT webhook_projects_pkey PRIMARY KEY (webhook_id, project_id);


--
-- Name: webhooks webhooks_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.webhooks
    ADD CONSTRAINT webhooks_pkey PRIMARY KEY (id);


--
-- Name: wiki_draft_people wiki_draft_people_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.wiki_draft_people
    ADD CONSTRAINT wiki_draft_people_pkey PRIMARY KEY (draft, client);


--
-- Name: wiki_draft_steps wiki_draft_steps_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.wiki_draft_steps
    ADD CONSTRAINT wiki_draft_steps_pkey PRIMARY KEY (id);


--
-- Name: wiki_drafts wiki_drafts_page_id_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.wiki_drafts
    ADD CONSTRAINT wiki_drafts_page_id_key UNIQUE (page_id);


--
-- Name: wiki_drafts wiki_drafts_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.wiki_drafts
    ADD CONSTRAINT wiki_drafts_pkey PRIMARY KEY (id);


--
-- Name: wiki_files wiki_files_link; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.wiki_files
    ADD CONSTRAINT wiki_files_link UNIQUE NULLS NOT DISTINCT (id, page_id);


--
-- Name: wiki_pages wiki_pages_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.wiki_pages
    ADD CONSTRAINT wiki_pages_pkey PRIMARY KEY (id);


--
-- Name: wiki_versions wiki_versions_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.wiki_versions
    ADD CONSTRAINT wiki_versions_pkey PRIMARY KEY (page_id, revision);


--
-- Name: work_items work_items_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.work_items
    ADD CONSTRAINT work_items_pkey PRIMARY KEY (id);


--
-- Name: work_items work_items_project_id_number_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.work_items
    ADD CONSTRAINT work_items_project_id_number_key UNIQUE (project_id, number);


--
-- Name: workflow_label_defaults workflow_label_defaults_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.workflow_label_defaults
    ADD CONSTRAINT workflow_label_defaults_pkey PRIMARY KEY (default_key);


--
-- Name: workspace_logos workspace_logos_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.workspace_logos
    ADD CONSTRAINT workspace_logos_pkey PRIMARY KEY (name);


--
-- Name: admin_notices_open; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX admin_notices_open ON public.admin_notices USING btree (kind) WHERE (dismissed_at IS NULL);


--
-- Name: ai_account_models_model; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX ai_account_models_model ON public.ai_account_models USING btree (model_id);


--
-- Name: ai_usage_period; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX ai_usage_period ON public.ai_usage USING btree (created_at);


--
-- Name: bots_current; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX bots_current ON public.bots USING btree (key, COALESCE(connection, ''::text)) WHERE (retired_at IS NULL);


--
-- Name: code_host_deliveries_received_at; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX code_host_deliveries_received_at ON public.code_host_deliveries USING btree (received_at);


--
-- Name: code_host_objects_number; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX code_host_objects_number ON public.code_host_objects USING btree (host, repository_id, number) WHERE (number IS NOT NULL);


--
-- Name: code_hosts_app_kind; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX code_hosts_app_kind ON public.code_hosts USING btree (kind) WHERE app;


--
-- Name: external_conversation_posts_due; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX external_conversation_posts_due ON public.external_conversation_posts USING btree (due_at) WHERE (sent_at IS NULL);


--
-- Name: files_created; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX files_created ON public.files USING btree (created_at);


--
-- Name: github_deliveries_received; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX github_deliveries_received ON public.github_deliveries USING btree (received_at DESC);


--
-- Name: imported_items_item; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX imported_items_item ON public.imported_items USING btree (item_id);


--
-- Name: inbox_entries_activity; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX inbox_entries_activity ON public.inbox_entries USING btree (activity_id);


--
-- Name: inbox_entries_first_activity; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX inbox_entries_first_activity ON public.inbox_entries USING btree (first_activity_id) WHERE (first_activity_id IS NOT NULL);


--
-- Name: inbox_queue_ready; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX inbox_queue_ready ON public.inbox_queue USING btree (ready_at);


--
-- Name: item_activities_code_object; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX item_activities_code_object ON public.item_activities USING btree (code_object_id) WHERE (code_object_id IS NOT NULL);


--
-- Name: item_activities_comment; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX item_activities_comment ON public.item_activities USING btree (comment_id) WHERE (comment_id IS NOT NULL);


--
-- Name: item_activities_comments; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX item_activities_comments ON public.item_activities USING btree (item_id) WHERE (field = 'comment'::text);


--
-- Name: item_activities_created_at; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX item_activities_created_at ON public.item_activities USING btree (created_at);


--
-- Name: item_activities_latest; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX item_activities_latest ON public.item_activities USING btree (item_id, created_at DESC, id DESC);


--
-- Name: item_assignees_person; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX item_assignees_person ON public.item_assignees USING btree (person_id);


--
-- Name: item_attachments_comment; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX item_attachments_comment ON public.item_attachments USING btree (comment_id) WHERE (comment_id IS NOT NULL);


--
-- Name: item_attachments_draft; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX item_attachments_draft ON public.item_attachments USING btree (created_at) WHERE draft;


--
-- Name: item_attachments_file; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX item_attachments_file ON public.item_attachments USING btree (id);


--
-- Name: item_code_links_object; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX item_code_links_object ON public.item_code_links USING btree (object_id);


--
-- Name: item_comments_item; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX item_comments_item ON public.item_comments USING btree (item_id) WHERE (deleted_at IS NULL);


--
-- Name: item_comments_replies; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX item_comments_replies ON public.item_comments USING btree (reply_to) WHERE (reply_to IS NOT NULL);


--
-- Name: item_comments_words; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX item_comments_words ON public.item_comments USING gin (to_tsvector('english'::regconfig, body)) WHERE (deleted_at IS NULL);


--
-- Name: item_external_conversation_links_object; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX item_external_conversation_links_object ON public.item_external_conversation_links USING btree (object_id);


--
-- Name: item_field_values_field; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX item_field_values_field ON public.item_field_values USING btree (project_id, field_id);


--
-- Name: item_former_keys_item; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX item_former_keys_item ON public.item_former_keys USING btree (item_id);


--
-- Name: item_imports_one_at_a_time; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX item_imports_one_at_a_time ON public.item_imports USING btree (project_id) WHERE (phase = ANY (ARRAY['fetching'::text, 'mapping'::text, 'importing'::text]));


--
-- Name: item_imports_project; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX item_imports_project ON public.item_imports USING btree (project_id, started_at DESC);


--
-- Name: item_labels_label; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX item_labels_label ON public.item_labels USING btree (label_id);


--
-- Name: item_merge_rules_set_by; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX item_merge_rules_set_by ON public.item_merge_rules USING btree (set_by);


--
-- Name: item_relations_target; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX item_relations_target ON public.item_relations USING btree (target_id);


--
-- Name: item_text_version_files_file; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX item_text_version_files_file ON public.item_text_version_files USING btree (file_id);


--
-- Name: item_text_versions_comment; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX item_text_versions_comment ON public.item_text_versions USING btree (comment_id) WHERE (comment_id IS NOT NULL);


--
-- Name: item_text_versions_text; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX item_text_versions_text ON public.item_text_versions USING btree (item_id, comment_id, version) NULLS NOT DISTINCT;


--
-- Name: notification_deliveries_due; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX notification_deliveries_due ON public.notification_deliveries USING btree (due_at);


--
-- Name: notification_deliveries_entry; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX notification_deliveries_entry ON public.notification_deliveries USING btree (person_id, activity_id);


--
-- Name: notification_due; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX notification_due ON public.notification_deliveries USING btree (provider, due_at);


--
-- Name: notification_queue_activity; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX notification_queue_activity ON public.notification_queue USING btree (activity_id);


--
-- Name: oauth_apps_owner_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX oauth_apps_owner_id ON public.oauth_apps USING btree (owner_id);


--
-- Name: oauth_grants_app; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX oauth_grants_app ON public.oauth_grants USING btree (app_id);


--
-- Name: oauth_grants_person; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX oauth_grants_person ON public.oauth_grants USING btree (person_id);


--
-- Name: oauth_grants_provider; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX oauth_grants_provider ON public.oauth_grants USING btree (provider_id, provider_session) WHERE (provider_id IS NOT NULL);


--
-- Name: oauth_secrets_app; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX oauth_secrets_app ON public.oauth_secrets USING btree (app_id);


--
-- Name: oauth_tokens_grant; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX oauth_tokens_grant ON public.oauth_tokens USING btree (grant_id);


--
-- Name: passkeys_person; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX passkeys_person ON public.passkeys USING btree (person_id);


--
-- Name: pending_sign_in_links_expires; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX pending_sign_in_links_expires ON public.pending_sign_in_links USING btree (expires_at);


--
-- Name: person_roles_machine_role; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX person_roles_machine_role ON public.person_roles USING btree (role) WHERE (role_kind = 'machine'::text);


--
-- Name: pilot_actions_item; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX pilot_actions_item ON public.pilot_actions USING btree (item_id);


--
-- Name: pilot_actions_project; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX pilot_actions_project ON public.pilot_actions USING btree (project_id);


--
-- Name: pilot_actions_request; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX pilot_actions_request ON public.pilot_actions USING btree (request_id) WHERE (request_id IS NOT NULL);


--
-- Name: pilot_actions_session; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX pilot_actions_session ON public.pilot_actions USING btree (session_id, created_at, call_id, "position");


--
-- Name: pilot_connections_name; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX pilot_connections_name ON public.pilot_connections USING btree (lower(name));


--
-- Name: pilot_memories_item; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX pilot_memories_item ON public.pilot_memories USING btree (item_id) WHERE (item_id IS NOT NULL);


--
-- Name: pilot_memories_person; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX pilot_memories_person ON public.pilot_memories USING btree (person_id, used_at DESC);


--
-- Name: pilot_memories_words; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX pilot_memories_words ON public.pilot_memories USING gin (to_tsvector('english'::regconfig, text));


--
-- Name: pilot_messages_session; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX pilot_messages_session ON public.pilot_messages USING btree (session_id, id);


--
-- Name: pilot_messages_waiting; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX pilot_messages_waiting ON public.pilot_messages USING btree (session_id, id) WHERE (state <> ''::text);


--
-- Name: pilot_messages_words; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX pilot_messages_words ON public.pilot_messages USING gin (to_tsvector('english'::regconfig, text)) WHERE (text <> ''::text);


--
-- Name: pilot_ratings_created; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX pilot_ratings_created ON public.pilot_ratings USING btree (created_at);


--
-- Name: pilot_request_calls_request; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX pilot_request_calls_request ON public.pilot_request_calls USING btree (request_id);


--
-- Name: pilot_requests_period; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX pilot_requests_period ON public.pilot_requests USING btree (created_at);


--
-- Name: pilot_requests_running; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX pilot_requests_running ON public.pilot_requests USING btree (person_id) WHERE (status = 'running'::text);


--
-- Name: pilot_session_files_file; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX pilot_session_files_file ON public.pilot_session_files USING btree (id);


--
-- Name: pilot_sessions_archived; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX pilot_sessions_archived ON public.pilot_sessions USING btree (used_at) WHERE (archived_at IS NOT NULL);


--
-- Name: pilot_sessions_item; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX pilot_sessions_item ON public.pilot_sessions USING btree (item_id) WHERE (item_id IS NOT NULL);


--
-- Name: pilot_sessions_owner; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX pilot_sessions_owner ON public.pilot_sessions USING btree (person_id, used_at DESC);


--
-- Name: pilot_sessions_parent; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX pilot_sessions_parent ON public.pilot_sessions USING btree (parent_id) WHERE (parent_id IS NOT NULL);


--
-- Name: pilot_sessions_place; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX pilot_sessions_place ON public.pilot_sessions USING btree (person_id, surface, place_key, used_at DESC) WHERE (place_key <> ''::text);


--
-- Name: pilot_sessions_used; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX pilot_sessions_used ON public.pilot_sessions USING btree (used_at);


--
-- Name: pilot_tool_calls_connection; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX pilot_tool_calls_connection ON public.pilot_tool_calls USING btree (connection_id, id DESC);


--
-- Name: project_field_options_name; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX project_field_options_name ON public.project_field_options USING btree (field_id, lower(name));


--
-- Name: project_fields_name; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX project_fields_name ON public.project_fields USING btree (project_id, lower(name));


--
-- Name: project_repositories_source_idx; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX project_repositories_source_idx ON public.project_repositories USING btree (host, repository_id);


--
-- Name: push_recipient; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX push_recipient ON public.push_devices USING btree (person_id);


--
-- Name: reminder_runs_inbox; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX reminder_runs_inbox ON public.reminder_runs USING btree (person_id, created_at DESC);


--
-- Name: reminder_runs_pending; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX reminder_runs_pending ON public.reminder_runs USING btree (retry_at) WHERE (pending <> '{}'::text[]);


--
-- Name: reminders_due; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX reminders_due ON public.reminders USING btree (next_at) WHERE (next_at IS NOT NULL);


--
-- Name: reminders_item; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX reminders_item ON public.reminders USING btree (item_id) WHERE (item_id IS NOT NULL);


--
-- Name: reminders_owner; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX reminders_owner ON public.reminders USING btree (person_id, created_at);


--
-- Name: roles_name; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX roles_name ON public.roles USING btree (kind, lower(name));


--
-- Name: saved_views_project_default; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX saved_views_project_default ON public.saved_views USING btree (project_id) WHERE project_default;


--
-- Name: saved_views_slug; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX saved_views_slug ON public.saved_views USING btree (project_id, slug);


--
-- Name: seen_changes_created_at; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX seen_changes_created_at ON public.seen_changes USING btree (created_at);


--
-- Name: slack_files_comment; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX slack_files_comment ON public.slack_files USING btree (comment_id) WHERE (comment_id IS NOT NULL);


--
-- Name: slack_files_due; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX slack_files_due ON public.slack_files USING btree (due_at, id);


--
-- Name: webhook_deliveries_activity; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX webhook_deliveries_activity ON public.webhook_deliveries USING btree (activity_id);


--
-- Name: webhook_deliveries_due; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX webhook_deliveries_due ON public.webhook_deliveries USING btree (due_at) WHERE (due_at IS NOT NULL);


--
-- Name: webhook_deliveries_latest; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX webhook_deliveries_latest ON public.webhook_deliveries USING btree (webhook_id, created_at DESC);


--
-- Name: wiki_draft_steps_draft; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX wiki_draft_steps_draft ON public.wiki_draft_steps USING btree (draft, id);


--
-- Name: wiki_files_draft; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX wiki_files_draft ON public.wiki_files USING btree (created_at) WHERE (page_id IS NULL);


--
-- Name: wiki_files_page; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX wiki_files_page ON public.wiki_files USING btree (page_id);


--
-- Name: wiki_files_versions; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX wiki_files_versions ON public.wiki_files USING btree (version_of);


--
-- Name: wiki_pages_doc; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX wiki_pages_doc ON public.wiki_pages USING gin (doc) WHERE (deleted_at IS NULL);


--
-- Name: wiki_pages_private; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX wiki_pages_private ON public.wiki_pages USING btree (private_to) WHERE (private_to IS NOT NULL);


--
-- Name: wiki_pages_title_trigrams; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX wiki_pages_title_trigrams ON public.wiki_pages USING gin (lower(title) public.gin_trgm_ops) WHERE (deleted_at IS NULL);


--
-- Name: work_item_single_parent; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX work_item_single_parent ON public.item_relations USING btree (source_id) WHERE (kind = 'parent'::text);


--
-- Name: work_items_board; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX work_items_board ON public.work_items USING btree (project_id, closed_at, state_id) WHERE (archived_at IS NULL);


--
-- Name: work_items_closed_page; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX work_items_closed_page ON public.work_items USING btree (state_id, closed_at DESC, number DESC) WHERE ((archived_at IS NULL) AND (closed_at IS NOT NULL));


--
-- Name: work_items_rank; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX work_items_rank ON public.work_items USING btree (project_id, rank);


--
-- Name: work_items_title_trigrams; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX work_items_title_trigrams ON public.work_items USING gin (lower(title) public.gin_trgm_ops);


--
-- Name: work_items_words; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX work_items_words ON public.work_items USING gin (to_tsvector('english'::regconfig, ((title || ' '::text) || description)));


--
-- Name: comment_reactions announce_delete; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_delete AFTER DELETE ON public.comment_reactions REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.reactions_changed();


--
-- Name: cycles announce_delete; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_delete AFTER DELETE ON public.cycles REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.projects_changed();


--
-- Name: item_activities announce_delete; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_delete AFTER DELETE ON public.item_activities REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.items_changed();


--
-- Name: item_assignees announce_delete; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_delete AFTER DELETE ON public.item_assignees REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.items_changed();


--
-- Name: item_attachments announce_delete; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_delete AFTER DELETE ON public.item_attachments REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.items_changed();


--
-- Name: item_code_links announce_delete; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_delete AFTER DELETE ON public.item_code_links REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.items_changed();


--
-- Name: item_external_conversation_links announce_delete; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_delete AFTER DELETE ON public.item_external_conversation_links REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.items_changed();


--
-- Name: item_labels announce_delete; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_delete AFTER DELETE ON public.item_labels REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.items_changed();


--
-- Name: item_links announce_delete; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_delete AFTER DELETE ON public.item_links REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.items_changed();


--
-- Name: item_merge_rules announce_delete; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_delete AFTER DELETE ON public.item_merge_rules REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.items_changed();


--
-- Name: item_relations announce_delete; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_delete AFTER DELETE ON public.item_relations REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.projects_changed();


--
-- Name: labels announce_delete; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_delete AFTER DELETE ON public.labels REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.projects_changed();


--
-- Name: modules announce_delete; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_delete AFTER DELETE ON public.modules REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.projects_changed();


--
-- Name: project_fields announce_delete; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_delete AFTER DELETE ON public.project_fields REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.projects_changed();


--
-- Name: project_members announce_delete; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_delete AFTER DELETE ON public.project_members REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.projects_changed();


--
-- Name: project_states announce_delete; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_delete AFTER DELETE ON public.project_states REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.projects_changed();


--
-- Name: work_items announce_delete; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_delete AFTER DELETE ON public.work_items REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.projects_changed();


--
-- Name: comment_reactions announce_insert; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_insert AFTER INSERT ON public.comment_reactions REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.reactions_changed();


--
-- Name: cycles announce_insert; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_insert AFTER INSERT ON public.cycles REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.projects_changed();


--
-- Name: item_activities announce_insert; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_insert AFTER INSERT ON public.item_activities REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.items_changed();


--
-- Name: item_assignees announce_insert; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_insert AFTER INSERT ON public.item_assignees REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.items_changed();


--
-- Name: item_attachments announce_insert; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_insert AFTER INSERT ON public.item_attachments REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.items_changed();


--
-- Name: item_code_links announce_insert; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_insert AFTER INSERT ON public.item_code_links REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.items_changed();


--
-- Name: item_external_conversation_links announce_insert; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_insert AFTER INSERT ON public.item_external_conversation_links REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.items_changed();


--
-- Name: item_labels announce_insert; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_insert AFTER INSERT ON public.item_labels REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.items_changed();


--
-- Name: item_links announce_insert; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_insert AFTER INSERT ON public.item_links REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.items_changed();


--
-- Name: item_merge_rules announce_insert; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_insert AFTER INSERT ON public.item_merge_rules REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.items_changed();


--
-- Name: item_relations announce_insert; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_insert AFTER INSERT ON public.item_relations REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.projects_changed();


--
-- Name: labels announce_insert; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_insert AFTER INSERT ON public.labels REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.projects_changed();


--
-- Name: modules announce_insert; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_insert AFTER INSERT ON public.modules REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.projects_changed();


--
-- Name: project_fields announce_insert; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_insert AFTER INSERT ON public.project_fields REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.projects_changed();


--
-- Name: project_members announce_insert; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_insert AFTER INSERT ON public.project_members REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.projects_changed();


--
-- Name: project_states announce_insert; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_insert AFTER INSERT ON public.project_states REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.projects_changed();


--
-- Name: work_items announce_insert; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_insert AFTER INSERT ON public.work_items REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.projects_changed();


--
-- Name: cycles announce_update; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_update AFTER UPDATE ON public.cycles REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.projects_changed();


--
-- Name: item_activities announce_update; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_update AFTER UPDATE ON public.item_activities REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.items_changed();


--
-- Name: item_assignees announce_update; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_update AFTER UPDATE ON public.item_assignees REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.items_changed();


--
-- Name: item_attachments announce_update; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_update AFTER UPDATE ON public.item_attachments REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.items_changed();


--
-- Name: item_code_links announce_update; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_update AFTER UPDATE ON public.item_code_links REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.items_changed();


--
-- Name: item_external_conversation_links announce_update; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_update AFTER UPDATE ON public.item_external_conversation_links REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.items_changed();


--
-- Name: item_labels announce_update; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_update AFTER UPDATE ON public.item_labels REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.items_changed();


--
-- Name: item_links announce_update; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_update AFTER UPDATE ON public.item_links REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.items_changed();


--
-- Name: item_merge_rules announce_update; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_update AFTER UPDATE ON public.item_merge_rules REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.items_changed();


--
-- Name: item_relations announce_update; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_update AFTER UPDATE ON public.item_relations REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.projects_changed();


--
-- Name: labels announce_update; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_update AFTER UPDATE ON public.labels REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.projects_changed();


--
-- Name: modules announce_update; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_update AFTER UPDATE ON public.modules REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.projects_changed();


--
-- Name: project_fields announce_update; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_update AFTER UPDATE ON public.project_fields REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.projects_changed();


--
-- Name: project_members announce_update; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_update AFTER UPDATE ON public.project_members REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.projects_changed();


--
-- Name: project_states announce_update; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_update AFTER UPDATE ON public.project_states REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.projects_changed();


--
-- Name: work_items announce_update; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER announce_update AFTER UPDATE ON public.work_items REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION public.projects_changed();


--
-- Name: item_assignees assign_people_only; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER assign_people_only BEFORE INSERT ON public.item_assignees FOR EACH ROW EXECUTE FUNCTION public.people_only();


--
-- Name: item_activities blocker_changed; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER blocker_changed AFTER INSERT ON public.item_activities FOR EACH ROW WHEN ((new.field = ANY (ARRAY['state'::text, 'archive'::text]))) EXECUTE FUNCTION public.blocker_changed();


--
-- Name: pilot_actions count_decision; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER count_decision AFTER UPDATE OF status ON public.pilot_actions FOR EACH ROW WHEN ((old.status IS DISTINCT FROM new.status)) EXECUTE FUNCTION public.count_suggestion();


--
-- Name: pilot_actions count_suggestion; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER count_suggestion AFTER INSERT ON public.pilot_actions FOR EACH ROW EXECUTE FUNCTION public.count_suggestion();


--
-- Name: project_states default_state_aliases; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER default_state_aliases BEFORE INSERT ON public.project_states FOR EACH ROW EXECUTE FUNCTION public.seed_state_aliases();


--
-- Name: item_activities find_mentions; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER find_mentions BEFORE INSERT OR UPDATE OF new_value ON public.item_activities FOR EACH ROW EXECUTE FUNCTION public.find_mentions();


--
-- Name: code_hosts forget_code_host; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER forget_code_host AFTER DELETE ON public.code_hosts FOR EACH ROW EXECUTE FUNCTION public.forget_code_host();


--
-- Name: work_items item_closed_at; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER item_closed_at BEFORE INSERT OR UPDATE OF state_id, completed_at ON public.work_items FOR EACH ROW EXECUTE FUNCTION public.item_closed_at();


--
-- Name: code_host_apps keep_app_host; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER keep_app_host AFTER INSERT OR UPDATE OF address ON public.code_host_apps FOR EACH ROW EXECUTE FUNCTION public.keep_app_host();


--
-- Name: people keep_known_time_zone; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER keep_known_time_zone BEFORE INSERT OR UPDATE OF time_zone ON public.people FOR EACH ROW EXECUTE FUNCTION public.keep_known_time_zone();


--
-- Name: wiki_pages keep_wiki_files; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER keep_wiki_files AFTER INSERT OR UPDATE OF body ON public.wiki_pages FOR EACH ROW WHEN ((strpos(new.body, '](file:'::text) > 0)) EXECUTE FUNCTION public.keep_wiki_files();


--
-- Name: wiki_pages keep_wiki_version; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER keep_wiki_version AFTER INSERT OR UPDATE OF revision, private_to ON public.wiki_pages FOR EACH ROW EXECUTE FUNCTION public.keep_wiki_version();


--
-- Name: account_keys keys_changed; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER keys_changed AFTER INSERT OR DELETE OR UPDATE OF secret_hash, expires_at, person_id ON public.account_keys FOR EACH STATEMENT EXECUTE FUNCTION public.keys_changed();


--
-- Name: people keys_changed; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER keys_changed AFTER UPDATE OF active, deleted_at, name ON public.people FOR EACH STATEMENT EXECUTE FUNCTION public.keys_changed();


--
-- Name: person_roles keys_changed; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER keys_changed AFTER INSERT OR DELETE OR UPDATE ON public.person_roles FOR EACH STATEMENT EXECUTE FUNCTION public.keys_changed();


--
-- Name: role_permissions keys_changed; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER keys_changed AFTER INSERT OR DELETE OR UPDATE ON public.role_permissions FOR EACH STATEMENT EXECUTE FUNCTION public.keys_changed();


--
-- Name: person_roles member_role_kind; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER member_role_kind BEFORE INSERT OR UPDATE ON public.person_roles FOR EACH ROW EXECUTE FUNCTION public.member_role_kind();


--
-- Name: wiki_files number_wiki_file; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER number_wiki_file BEFORE INSERT OR UPDATE OF page_id ON public.wiki_files FOR EACH ROW EXECUTE FUNCTION public.number_wiki_file();


--
-- Name: item_activities queue_external_conversation_post; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER queue_external_conversation_post AFTER INSERT ON public.item_activities FOR EACH ROW WHEN ((new.via <> 'import'::text)) EXECUTE FUNCTION public.queue_external_conversation_post();


--
-- Name: item_activities queue_notification; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER queue_notification AFTER INSERT ON public.item_activities FOR EACH ROW WHEN (((new.field <> ALL (ARRAY['reminder'::text, 'code'::text, 'comment deleted'::text, 'comment restored'::text])) AND ((new.field <> 'comment edited'::text) OR (cardinality(new.mentions) > 0)) AND (new.via <> ALL (ARRAY['import'::text, 'restore'::text])))) EXECUTE FUNCTION public.queue_notification();


--
-- Name: work_items rank_item; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER rank_item BEFORE INSERT ON public.work_items FOR EACH ROW EXECUTE FUNCTION public.rank_item();


--
-- Name: item_relations relation_scope; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER relation_scope BEFORE INSERT OR UPDATE ON public.item_relations FOR EACH ROW EXECUTE FUNCTION public.relation_scope();


--
-- Name: code_host_apps retire_app_host_bot; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER retire_app_host_bot AFTER DELETE ON public.code_host_apps FOR EACH ROW EXECUTE FUNCTION public.retire_app_host_bot();


--
-- Name: saved_views saved_view_slug; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER saved_view_slug BEFORE INSERT OR UPDATE ON public.saved_views FOR EACH ROW EXECUTE FUNCTION public.saved_view_slug();


--
-- Name: project_states seed_project_view; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER seed_project_view AFTER INSERT ON public.project_states REFERENCING NEW TABLE AS added FOR EACH STATEMENT EXECUTE FUNCTION public.seed_project_views();


--
-- Name: item_activities touch_item; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER touch_item AFTER INSERT ON public.item_activities FOR EACH ROW WHEN ((new.field <> ALL (ARRAY['reminder'::text, 'code'::text, 'comment edited'::text]))) EXECUTE FUNCTION public.touch_item();


--
-- Name: item_relations work_item_parent_changed; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER work_item_parent_changed BEFORE INSERT OR UPDATE ON public.item_relations FOR EACH ROW WHEN ((new.kind = 'parent'::text)) EXECUTE FUNCTION public.check_relation_parent();


--
-- Name: account_keys account_keys_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.account_keys
    ADD CONSTRAINT account_keys_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: ai_account_models ai_account_models_account_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.ai_account_models
    ADD CONSTRAINT ai_account_models_account_id_fkey FOREIGN KEY (account_id) REFERENCES public.ai_accounts(id) ON DELETE CASCADE;


--
-- Name: ai_account_models ai_account_models_model_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.ai_account_models
    ADD CONSTRAINT ai_account_models_model_id_fkey FOREIGN KEY (model_id) REFERENCES public.ai_models(id) ON DELETE CASCADE;


--
-- Name: ai_usage ai_usage_ai_account_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.ai_usage
    ADD CONSTRAINT ai_usage_ai_account_id_fkey FOREIGN KEY (ai_account_id) REFERENCES public.ai_accounts(id) ON DELETE SET NULL;


--
-- Name: bots bots_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.bots
    ADD CONSTRAINT bots_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.people(id);


--
-- Name: browser_notification_windows browser_notification_windows_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.browser_notification_windows
    ADD CONSTRAINT browser_notification_windows_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.person_roles(person_id) ON DELETE CASCADE;


--
-- Name: calendar_links calendar_links_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.calendar_links
    ADD CONSTRAINT calendar_links_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: code_host_accounts code_host_accounts_host_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.code_host_accounts
    ADD CONSTRAINT code_host_accounts_host_id_fkey FOREIGN KEY (host_id) REFERENCES public.code_hosts(id) ON DELETE CASCADE;


--
-- Name: code_host_accounts code_host_accounts_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.code_host_accounts
    ADD CONSTRAINT code_host_accounts_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: code_host_deliveries code_host_deliveries_host_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.code_host_deliveries
    ADD CONSTRAINT code_host_deliveries_host_id_fkey FOREIGN KEY (host_id) REFERENCES public.code_hosts(id) ON DELETE CASCADE;


--
-- Name: code_host_logins code_host_logins_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.code_host_logins
    ADD CONSTRAINT code_host_logins_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: code_host_logins code_host_logins_site_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.code_host_logins
    ADD CONSTRAINT code_host_logins_site_fkey FOREIGN KEY (site) REFERENCES public.code_host_apps(kind) ON DELETE CASCADE;


--
-- Name: code_host_repositories code_host_repositories_host_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.code_host_repositories
    ADD CONSTRAINT code_host_repositories_host_id_fkey FOREIGN KEY (host_id) REFERENCES public.code_hosts(id) ON DELETE CASCADE;


--
-- Name: comment_reactions comment_reactions_comment_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.comment_reactions
    ADD CONSTRAINT comment_reactions_comment_id_fkey FOREIGN KEY (comment_id) REFERENCES public.item_comments(id) ON DELETE CASCADE;


--
-- Name: comment_reactions comment_reactions_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.comment_reactions
    ADD CONSTRAINT comment_reactions_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: cycles cycles_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.cycles
    ADD CONSTRAINT cycles_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.projects(id) ON DELETE CASCADE;


--
-- Name: external_conversation_posts external_conversation_posts_activity_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.external_conversation_posts
    ADD CONSTRAINT external_conversation_posts_activity_id_fkey FOREIGN KEY (activity_id) REFERENCES public.item_activities(id) ON DELETE CASCADE;


--
-- Name: external_conversation_posts external_conversation_posts_item_id_object_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.external_conversation_posts
    ADD CONSTRAINT external_conversation_posts_item_id_object_id_fkey FOREIGN KEY (item_id, object_id) REFERENCES public.item_external_conversation_links(item_id, object_id) ON DELETE CASCADE;


--
-- Name: external_conversation_posts external_conversation_posts_shared_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.external_conversation_posts
    ADD CONSTRAINT external_conversation_posts_shared_by_fkey FOREIGN KEY (shared_by) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: files files_uploaded_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.files
    ADD CONSTRAINT files_uploaded_by_fkey FOREIGN KEY (uploaded_by) REFERENCES public.people(id);


--
-- Name: github_account_states github_account_states_one_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.github_account_states
    ADD CONSTRAINT github_account_states_one_fkey FOREIGN KEY (one) REFERENCES public.github_registered_apps(one) ON DELETE CASCADE;


--
-- Name: github_account_states github_account_states_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.github_account_states
    ADD CONSTRAINT github_account_states_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: github_accounts github_accounts_one_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.github_accounts
    ADD CONSTRAINT github_accounts_one_fkey FOREIGN KEY (one) REFERENCES public.github_registered_apps(one) ON DELETE CASCADE;


--
-- Name: github_accounts github_accounts_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.github_accounts
    ADD CONSTRAINT github_accounts_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: github_app_registration_states github_app_registration_states_actor_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.github_app_registration_states
    ADD CONSTRAINT github_app_registration_states_actor_id_fkey FOREIGN KEY (actor_id) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: github_installation_deliveries github_installation_deliveries_one_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.github_installation_deliveries
    ADD CONSTRAINT github_installation_deliveries_one_fkey FOREIGN KEY (one) REFERENCES public.github_registered_apps(one) ON DELETE CASCADE;


--
-- Name: imported_comments imported_comments_comment_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.imported_comments
    ADD CONSTRAINT imported_comments_comment_id_fkey FOREIGN KEY (comment_id) REFERENCES public.item_comments(id) ON DELETE CASCADE;


--
-- Name: imported_comments imported_comments_item_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.imported_comments
    ADD CONSTRAINT imported_comments_item_id_fkey FOREIGN KEY (item_id) REFERENCES public.work_items(id) ON DELETE CASCADE;


--
-- Name: imported_items imported_items_project_id_item_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.imported_items
    ADD CONSTRAINT imported_items_project_id_item_id_fkey FOREIGN KEY (project_id, item_id) REFERENCES public.work_items(project_id, id) ON DELETE CASCADE;


--
-- Name: inbox_entries inbox_entries_activity_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.inbox_entries
    ADD CONSTRAINT inbox_entries_activity_id_fkey FOREIGN KEY (activity_id) REFERENCES public.item_activities(id) ON DELETE CASCADE;


--
-- Name: inbox_entries inbox_entries_first_activity_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.inbox_entries
    ADD CONSTRAINT inbox_entries_first_activity_id_fkey FOREIGN KEY (first_activity_id) REFERENCES public.item_activities(id) ON DELETE SET NULL;


--
-- Name: inbox_entries inbox_entries_reacted_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.inbox_entries
    ADD CONSTRAINT inbox_entries_reacted_by_fkey FOREIGN KEY (reacted_by) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: inbox_entries inbox_entries_recipient_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.inbox_entries
    ADD CONSTRAINT inbox_entries_recipient_id_fkey FOREIGN KEY (recipient_id) REFERENCES public.people(id);


--
-- Name: inbox_queue inbox_queue_activity_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.inbox_queue
    ADD CONSTRAINT inbox_queue_activity_id_fkey FOREIGN KEY (activity_id) REFERENCES public.item_activities(id) ON DELETE CASCADE;


--
-- Name: inbox_queue inbox_queue_first_activity_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.inbox_queue
    ADD CONSTRAINT inbox_queue_first_activity_id_fkey FOREIGN KEY (first_activity_id) REFERENCES public.item_activities(id) ON DELETE SET NULL;


--
-- Name: inbox_queue inbox_queue_recipient_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.inbox_queue
    ADD CONSTRAINT inbox_queue_recipient_id_fkey FOREIGN KEY (recipient_id) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: instance_history instance_history_actor_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.instance_history
    ADD CONSTRAINT instance_history_actor_id_fkey FOREIGN KEY (actor_id) REFERENCES public.people(id);


--
-- Name: instance_history instance_history_subject_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.instance_history
    ADD CONSTRAINT instance_history_subject_id_fkey FOREIGN KEY (subject_id) REFERENCES public.people(id);


--
-- Name: item_activities item_activities_actor_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_activities
    ADD CONSTRAINT item_activities_actor_id_fkey FOREIGN KEY (actor_id) REFERENCES public.people(id);


--
-- Name: item_activities item_activities_code_object_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_activities
    ADD CONSTRAINT item_activities_code_object_id_fkey FOREIGN KEY (code_object_id) REFERENCES public.code_host_objects(id) ON DELETE SET NULL;


--
-- Name: item_activities item_activities_comment_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_activities
    ADD CONSTRAINT item_activities_comment_id_fkey FOREIGN KEY (comment_id) REFERENCES public.item_comments(id) ON DELETE CASCADE;


--
-- Name: item_activities item_activities_item_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_activities
    ADD CONSTRAINT item_activities_item_id_fkey FOREIGN KEY (item_id) REFERENCES public.work_items(id) ON DELETE CASCADE;


--
-- Name: item_activities item_activities_on_behalf_of_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_activities
    ADD CONSTRAINT item_activities_on_behalf_of_fkey FOREIGN KEY (on_behalf_of) REFERENCES public.people(id) ON DELETE SET NULL;


--
-- Name: item_assignees item_assignees_item_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_assignees
    ADD CONSTRAINT item_assignees_item_id_fkey FOREIGN KEY (item_id) REFERENCES public.work_items(id) ON DELETE CASCADE;


--
-- Name: item_assignees item_assignees_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_assignees
    ADD CONSTRAINT item_assignees_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: item_attachments item_attachments_comment_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_attachments
    ADD CONSTRAINT item_attachments_comment_id_fkey FOREIGN KEY (comment_id) REFERENCES public.item_comments(id) ON DELETE SET NULL;


--
-- Name: item_attachments item_attachments_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_attachments
    ADD CONSTRAINT item_attachments_id_fkey FOREIGN KEY (id) REFERENCES public.files(id);


--
-- Name: item_attachments item_attachments_item_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_attachments
    ADD CONSTRAINT item_attachments_item_id_fkey FOREIGN KEY (item_id) REFERENCES public.work_items(id) ON DELETE CASCADE;


--
-- Name: item_attachments item_attachments_uploaded_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_attachments
    ADD CONSTRAINT item_attachments_uploaded_by_fkey FOREIGN KEY (uploaded_by) REFERENCES public.people(id);


--
-- Name: item_code_links item_code_links_item_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_code_links
    ADD CONSTRAINT item_code_links_item_id_fkey FOREIGN KEY (item_id) REFERENCES public.work_items(id) ON DELETE CASCADE;


--
-- Name: item_code_links item_code_links_object_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_code_links
    ADD CONSTRAINT item_code_links_object_id_fkey FOREIGN KEY (object_id) REFERENCES public.code_host_objects(id) ON DELETE CASCADE;


--
-- Name: item_comments item_comments_answers_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_comments
    ADD CONSTRAINT item_comments_answers_fkey FOREIGN KEY (answers) REFERENCES public.item_comments(id) ON DELETE SET NULL;


--
-- Name: item_comments item_comments_author_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_comments
    ADD CONSTRAINT item_comments_author_id_fkey FOREIGN KEY (author_id) REFERENCES public.people(id);


--
-- Name: item_comments item_comments_deleted_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_comments
    ADD CONSTRAINT item_comments_deleted_by_fkey FOREIGN KEY (deleted_by) REFERENCES public.people(id) ON DELETE SET NULL;


--
-- Name: item_comments item_comments_item_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_comments
    ADD CONSTRAINT item_comments_item_id_fkey FOREIGN KEY (item_id) REFERENCES public.work_items(id) ON DELETE CASCADE;


--
-- Name: item_comments item_comments_on_behalf_of_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_comments
    ADD CONSTRAINT item_comments_on_behalf_of_fkey FOREIGN KEY (on_behalf_of) REFERENCES public.people(id) ON DELETE SET NULL;


--
-- Name: item_comments item_comments_reply_to_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_comments
    ADD CONSTRAINT item_comments_reply_to_fkey FOREIGN KEY (reply_to) REFERENCES public.item_comments(id) ON DELETE CASCADE;


--
-- Name: item_external_conversation_links item_external_conversation_links_item_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_external_conversation_links
    ADD CONSTRAINT item_external_conversation_links_item_id_fkey FOREIGN KEY (item_id) REFERENCES public.work_items(id) ON DELETE CASCADE;


--
-- Name: item_external_conversation_links item_external_conversation_links_linked_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_external_conversation_links
    ADD CONSTRAINT item_external_conversation_links_linked_by_fkey FOREIGN KEY (linked_by) REFERENCES public.people(id) ON DELETE SET NULL;


--
-- Name: item_external_conversation_links item_external_conversation_links_object_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_external_conversation_links
    ADD CONSTRAINT item_external_conversation_links_object_id_fkey FOREIGN KEY (object_id) REFERENCES public.external_conversation_objects(id) ON DELETE CASCADE;


--
-- Name: item_external_conversation_links item_external_conversation_links_updates_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_external_conversation_links
    ADD CONSTRAINT item_external_conversation_links_updates_by_fkey FOREIGN KEY (updates_by) REFERENCES public.people(id) ON DELETE SET NULL;


--
-- Name: item_field_values item_field_values_project_id_field_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_field_values
    ADD CONSTRAINT item_field_values_project_id_field_id_fkey FOREIGN KEY (project_id, field_id) REFERENCES public.project_fields(project_id, id) ON DELETE CASCADE;


--
-- Name: item_field_values item_field_values_project_id_item_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_field_values
    ADD CONSTRAINT item_field_values_project_id_item_id_fkey FOREIGN KEY (project_id, item_id) REFERENCES public.work_items(project_id, id) ON DELETE CASCADE;


--
-- Name: item_former_keys item_former_keys_item_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_former_keys
    ADD CONSTRAINT item_former_keys_item_id_fkey FOREIGN KEY (item_id) REFERENCES public.work_items(id) ON DELETE CASCADE;


--
-- Name: item_former_keys item_former_keys_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_former_keys
    ADD CONSTRAINT item_former_keys_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.projects(id) ON DELETE CASCADE;


--
-- Name: item_imports item_imports_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_imports
    ADD CONSTRAINT item_imports_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.projects(id) ON DELETE CASCADE;


--
-- Name: item_imports item_imports_started_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_imports
    ADD CONSTRAINT item_imports_started_by_fkey FOREIGN KEY (started_by) REFERENCES public.people(id);


--
-- Name: item_labels item_labels_project_id_item_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_labels
    ADD CONSTRAINT item_labels_project_id_item_id_fkey FOREIGN KEY (project_id, item_id) REFERENCES public.work_items(project_id, id) ON DELETE CASCADE;


--
-- Name: item_labels item_labels_project_id_label_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_labels
    ADD CONSTRAINT item_labels_project_id_label_id_fkey FOREIGN KEY (project_id, label_id) REFERENCES public.labels(project_id, id) ON DELETE CASCADE;


--
-- Name: item_links item_links_added_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_links
    ADD CONSTRAINT item_links_added_by_fkey FOREIGN KEY (added_by) REFERENCES public.people(id);


--
-- Name: item_links item_links_item_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_links
    ADD CONSTRAINT item_links_item_id_fkey FOREIGN KEY (item_id) REFERENCES public.work_items(id) ON DELETE CASCADE;


--
-- Name: item_merge_rules item_merge_rules_item_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_merge_rules
    ADD CONSTRAINT item_merge_rules_item_id_fkey FOREIGN KEY (item_id) REFERENCES public.work_items(id) ON DELETE CASCADE;


--
-- Name: item_merge_rules item_merge_rules_set_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_merge_rules
    ADD CONSTRAINT item_merge_rules_set_by_fkey FOREIGN KEY (set_by) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: item_relations item_relations_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_relations
    ADD CONSTRAINT item_relations_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.projects(id) ON DELETE CASCADE;


--
-- Name: item_relations item_relations_project_id_source_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_relations
    ADD CONSTRAINT item_relations_project_id_source_id_fkey FOREIGN KEY (project_id, source_id) REFERENCES public.work_items(project_id, id) ON DELETE CASCADE;


--
-- Name: item_relations item_relations_target_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_relations
    ADD CONSTRAINT item_relations_target_project_id_fkey FOREIGN KEY (target_project_id) REFERENCES public.projects(id) ON DELETE CASCADE;


--
-- Name: item_relations item_relations_target_project_id_target_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_relations
    ADD CONSTRAINT item_relations_target_project_id_target_id_fkey FOREIGN KEY (target_project_id, target_id) REFERENCES public.work_items(project_id, id) ON DELETE CASCADE;


--
-- Name: item_reminders item_reminders_item_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_reminders
    ADD CONSTRAINT item_reminders_item_id_fkey FOREIGN KEY (item_id) REFERENCES public.work_items(id) ON DELETE CASCADE;


--
-- Name: item_reminders item_reminders_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_reminders
    ADD CONSTRAINT item_reminders_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: item_templates item_templates_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_templates
    ADD CONSTRAINT item_templates_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.projects(id) ON DELETE CASCADE;


--
-- Name: item_text_version_files item_text_version_files_file_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_text_version_files
    ADD CONSTRAINT item_text_version_files_file_id_fkey FOREIGN KEY (file_id) REFERENCES public.files(id);


--
-- Name: item_text_version_files item_text_version_files_version_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_text_version_files
    ADD CONSTRAINT item_text_version_files_version_id_fkey FOREIGN KEY (version_id) REFERENCES public.item_text_versions(id) ON DELETE CASCADE;


--
-- Name: item_text_versions item_text_versions_comment_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_text_versions
    ADD CONSTRAINT item_text_versions_comment_id_fkey FOREIGN KEY (comment_id) REFERENCES public.item_comments(id) ON DELETE CASCADE;


--
-- Name: item_text_versions item_text_versions_edited_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_text_versions
    ADD CONSTRAINT item_text_versions_edited_by_fkey FOREIGN KEY (edited_by) REFERENCES public.people(id);


--
-- Name: item_text_versions item_text_versions_item_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_text_versions
    ADD CONSTRAINT item_text_versions_item_id_fkey FOREIGN KEY (item_id) REFERENCES public.work_items(id) ON DELETE CASCADE;


--
-- Name: item_watchers item_watchers_item_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_watchers
    ADD CONSTRAINT item_watchers_item_id_fkey FOREIGN KEY (item_id) REFERENCES public.work_items(id) ON DELETE CASCADE;


--
-- Name: item_watchers item_watchers_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.item_watchers
    ADD CONSTRAINT item_watchers_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: labels labels_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.labels
    ADD CONSTRAINT labels_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.projects(id) ON DELETE CASCADE;


--
-- Name: live_change_settings live_change_settings_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.live_change_settings
    ADD CONSTRAINT live_change_settings_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.person_roles(person_id) ON DELETE CASCADE;


--
-- Name: modules modules_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.modules
    ADD CONSTRAINT modules_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.projects(id) ON DELETE CASCADE;


--
-- Name: notification_accounts notification_accounts_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.notification_accounts
    ADD CONSTRAINT notification_accounts_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: notification_channel_settings notification_channel_settings_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.notification_channel_settings
    ADD CONSTRAINT notification_channel_settings_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.person_roles(person_id) ON DELETE CASCADE;


--
-- Name: notification_channel_settings notification_channel_settings_provider_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.notification_channel_settings
    ADD CONSTRAINT notification_channel_settings_provider_fkey FOREIGN KEY (provider) REFERENCES public.notification_channels(provider);


--
-- Name: notification_deliveries notification_deliveries_person_id_activity_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.notification_deliveries
    ADD CONSTRAINT notification_deliveries_person_id_activity_id_fkey FOREIGN KEY (person_id, activity_id) REFERENCES public.inbox_entries(recipient_id, activity_id) ON DELETE CASCADE;


--
-- Name: notification_deliveries notification_deliveries_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.notification_deliveries
    ADD CONSTRAINT notification_deliveries_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.person_roles(person_id) ON DELETE CASCADE;


--
-- Name: notification_deliveries notification_deliveries_provider_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.notification_deliveries
    ADD CONSTRAINT notification_deliveries_provider_fkey FOREIGN KEY (provider) REFERENCES public.notification_channels(provider);


--
-- Name: notification_queue notification_queue_activity_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.notification_queue
    ADD CONSTRAINT notification_queue_activity_id_fkey FOREIGN KEY (activity_id) REFERENCES public.item_activities(id) ON DELETE CASCADE;


--
-- Name: notification_rules notification_rules_place_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.notification_rules
    ADD CONSTRAINT notification_rules_place_id_fkey FOREIGN KEY (place_id) REFERENCES public.notification_channel_settings(id) ON DELETE CASCADE;


--
-- Name: oauth_apps oauth_apps_machine_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.oauth_apps
    ADD CONSTRAINT oauth_apps_machine_id_fkey FOREIGN KEY (machine_id) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: oauth_apps oauth_apps_owner_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.oauth_apps
    ADD CONSTRAINT oauth_apps_owner_id_fkey FOREIGN KEY (owner_id) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: oauth_codes oauth_codes_app_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.oauth_codes
    ADD CONSTRAINT oauth_codes_app_id_fkey FOREIGN KEY (app_id) REFERENCES public.oauth_apps(id) ON DELETE CASCADE;


--
-- Name: oauth_codes oauth_codes_grant_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.oauth_codes
    ADD CONSTRAINT oauth_codes_grant_id_fkey FOREIGN KEY (grant_id) REFERENCES public.oauth_grants(id) ON DELETE CASCADE;


--
-- Name: oauth_codes oauth_codes_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.oauth_codes
    ADD CONSTRAINT oauth_codes_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: oauth_grants oauth_grants_app_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.oauth_grants
    ADD CONSTRAINT oauth_grants_app_id_fkey FOREIGN KEY (app_id) REFERENCES public.oauth_apps(id) ON DELETE CASCADE;


--
-- Name: oauth_grants oauth_grants_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.oauth_grants
    ADD CONSTRAINT oauth_grants_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: oauth_grants oauth_grants_provider_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.oauth_grants
    ADD CONSTRAINT oauth_grants_provider_id_fkey FOREIGN KEY (provider_id) REFERENCES public.sign_in_providers(id) ON DELETE SET NULL;


--
-- Name: oauth_secrets oauth_secrets_app_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.oauth_secrets
    ADD CONSTRAINT oauth_secrets_app_id_fkey FOREIGN KEY (app_id) REFERENCES public.oauth_apps(id) ON DELETE CASCADE;


--
-- Name: oauth_tokens oauth_tokens_grant_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.oauth_tokens
    ADD CONSTRAINT oauth_tokens_grant_id_fkey FOREIGN KEY (grant_id) REFERENCES public.oauth_grants(id) ON DELETE CASCADE;


--
-- Name: passkeys passkeys_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.passkeys
    ADD CONSTRAINT passkeys_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: password_links password_links_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.password_links
    ADD CONSTRAINT password_links_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: pending_sign_in_links pending_sign_in_links_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pending_sign_in_links
    ADD CONSTRAINT pending_sign_in_links_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: pending_sign_in_links pending_sign_in_links_provider_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pending_sign_in_links
    ADD CONSTRAINT pending_sign_in_links_provider_id_fkey FOREIGN KEY (provider_id) REFERENCES public.sign_in_providers(id) ON DELETE CASCADE;


--
-- Name: person_roles person_roles_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.person_roles
    ADD CONSTRAINT person_roles_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.people(id);


--
-- Name: person_roles person_roles_provider_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.person_roles
    ADD CONSTRAINT person_roles_provider_id_fkey FOREIGN KEY (provider_id) REFERENCES public.sign_in_providers(id) ON DELETE SET NULL;


--
-- Name: person_roles person_roles_role; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.person_roles
    ADD CONSTRAINT person_roles_role FOREIGN KEY (role_kind, role) REFERENCES public.roles(kind, id);


--
-- Name: pilot_actions pilot_actions_item_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_actions
    ADD CONSTRAINT pilot_actions_item_id_fkey FOREIGN KEY (item_id) REFERENCES public.work_items(id) ON DELETE CASCADE;


--
-- Name: pilot_actions pilot_actions_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_actions
    ADD CONSTRAINT pilot_actions_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.projects(id) ON DELETE CASCADE;


--
-- Name: pilot_actions pilot_actions_request_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_actions
    ADD CONSTRAINT pilot_actions_request_id_fkey FOREIGN KEY (request_id) REFERENCES public.pilot_requests(id) ON DELETE SET NULL;


--
-- Name: pilot_actions pilot_actions_session_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_actions
    ADD CONSTRAINT pilot_actions_session_id_fkey FOREIGN KEY (session_id) REFERENCES public.pilot_sessions(id) ON DELETE CASCADE;


--
-- Name: pilot_connection_access pilot_connection_access_connection_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_connection_access
    ADD CONSTRAINT pilot_connection_access_connection_id_fkey FOREIGN KEY (connection_id) REFERENCES public.pilot_connections(id) ON DELETE CASCADE;


--
-- Name: pilot_connection_access pilot_connection_access_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_connection_access
    ADD CONSTRAINT pilot_connection_access_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: pilot_connection_access pilot_connection_access_role_kind_role_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_connection_access
    ADD CONSTRAINT pilot_connection_access_role_kind_role_fkey FOREIGN KEY (role_kind, role) REFERENCES public.roles(kind, id) ON DELETE CASCADE;


--
-- Name: pilot_connection_accounts pilot_connection_accounts_connection_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_connection_accounts
    ADD CONSTRAINT pilot_connection_accounts_connection_id_fkey FOREIGN KEY (connection_id) REFERENCES public.pilot_connections(id) ON DELETE CASCADE;


--
-- Name: pilot_connection_accounts pilot_connection_accounts_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_connection_accounts
    ADD CONSTRAINT pilot_connection_accounts_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: pilot_connection_projects pilot_connection_projects_connection_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_connection_projects
    ADD CONSTRAINT pilot_connection_projects_connection_id_fkey FOREIGN KEY (connection_id) REFERENCES public.pilot_connections(id) ON DELETE CASCADE;


--
-- Name: pilot_connection_projects pilot_connection_projects_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_connection_projects
    ADD CONSTRAINT pilot_connection_projects_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.projects(id) ON DELETE CASCADE;


--
-- Name: pilot_connection_states pilot_connection_states_connection_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_connection_states
    ADD CONSTRAINT pilot_connection_states_connection_id_fkey FOREIGN KEY (connection_id) REFERENCES public.pilot_connections(id) ON DELETE CASCADE;


--
-- Name: pilot_connection_states pilot_connection_states_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_connection_states
    ADD CONSTRAINT pilot_connection_states_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: pilot_connection_tool_access pilot_connection_tool_access_connection_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_connection_tool_access
    ADD CONSTRAINT pilot_connection_tool_access_connection_id_fkey FOREIGN KEY (connection_id) REFERENCES public.pilot_connections(id) ON DELETE CASCADE;


--
-- Name: pilot_connection_tool_access pilot_connection_tool_access_role_kind_role_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_connection_tool_access
    ADD CONSTRAINT pilot_connection_tool_access_role_kind_role_fkey FOREIGN KEY (role_kind, role) REFERENCES public.roles(kind, id) ON DELETE CASCADE;


--
-- Name: pilot_memories pilot_memories_item_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_memories
    ADD CONSTRAINT pilot_memories_item_id_fkey FOREIGN KEY (item_id) REFERENCES public.work_items(id) ON DELETE SET NULL;


--
-- Name: pilot_memories pilot_memories_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_memories
    ADD CONSTRAINT pilot_memories_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: pilot_memories pilot_memories_session_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_memories
    ADD CONSTRAINT pilot_memories_session_id_fkey FOREIGN KEY (session_id) REFERENCES public.pilot_sessions(id) ON DELETE SET NULL;


--
-- Name: pilot_messages pilot_messages_refers_session_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_messages
    ADD CONSTRAINT pilot_messages_refers_session_id_fkey FOREIGN KEY (refers_session_id) REFERENCES public.pilot_sessions(id) ON DELETE SET NULL;


--
-- Name: pilot_messages pilot_messages_request_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_messages
    ADD CONSTRAINT pilot_messages_request_id_fkey FOREIGN KEY (request_id) REFERENCES public.pilot_requests(id) ON DELETE SET NULL;


--
-- Name: pilot_messages pilot_messages_session_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_messages
    ADD CONSTRAINT pilot_messages_session_id_fkey FOREIGN KEY (session_id) REFERENCES public.pilot_sessions(id) ON DELETE CASCADE;


--
-- Name: pilot_project_settings pilot_project_settings_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_project_settings
    ADD CONSTRAINT pilot_project_settings_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.projects(id) ON DELETE CASCADE;


--
-- Name: pilot_ratings pilot_ratings_message_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_ratings
    ADD CONSTRAINT pilot_ratings_message_id_fkey FOREIGN KEY (message_id) REFERENCES public.pilot_messages(id) ON DELETE SET NULL;


--
-- Name: pilot_replies pilot_replies_answer_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_replies
    ADD CONSTRAINT pilot_replies_answer_id_fkey FOREIGN KEY (answer_id) REFERENCES public.item_comments(id) ON DELETE SET NULL;


--
-- Name: pilot_replies pilot_replies_question_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_replies
    ADD CONSTRAINT pilot_replies_question_id_fkey FOREIGN KEY (question_id) REFERENCES public.item_comments(id) ON DELETE CASCADE;


--
-- Name: pilot_replies pilot_replies_request_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_replies
    ADD CONSTRAINT pilot_replies_request_id_fkey FOREIGN KEY (request_id) REFERENCES public.pilot_requests(id) ON DELETE SET NULL;


--
-- Name: pilot_request_calls pilot_request_calls_request_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_request_calls
    ADD CONSTRAINT pilot_request_calls_request_id_fkey FOREIGN KEY (request_id) REFERENCES public.pilot_requests(id) ON DELETE CASCADE;


--
-- Name: pilot_request_calls pilot_request_calls_usage_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_request_calls
    ADD CONSTRAINT pilot_request_calls_usage_id_fkey FOREIGN KEY (usage_id) REFERENCES public.ai_usage(id) ON DELETE CASCADE;


--
-- Name: pilot_requests pilot_requests_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_requests
    ADD CONSTRAINT pilot_requests_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: pilot_requests pilot_requests_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_requests
    ADD CONSTRAINT pilot_requests_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.projects(id) ON DELETE SET NULL;


--
-- Name: pilot_requests pilot_requests_session_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_requests
    ADD CONSTRAINT pilot_requests_session_id_fkey FOREIGN KEY (session_id) REFERENCES public.pilot_sessions(id) ON DELETE SET NULL;


--
-- Name: pilot_session_files pilot_session_files_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_session_files
    ADD CONSTRAINT pilot_session_files_id_fkey FOREIGN KEY (id) REFERENCES public.files(id);


--
-- Name: pilot_session_files pilot_session_files_session_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_session_files
    ADD CONSTRAINT pilot_session_files_session_id_fkey FOREIGN KEY (session_id) REFERENCES public.pilot_sessions(id) ON DELETE CASCADE;


--
-- Name: pilot_session_projects pilot_session_projects_session_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_session_projects
    ADD CONSTRAINT pilot_session_projects_session_id_fkey FOREIGN KEY (session_id) REFERENCES public.pilot_sessions(id) ON DELETE CASCADE;


--
-- Name: pilot_sessions pilot_sessions_item_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_sessions
    ADD CONSTRAINT pilot_sessions_item_id_fkey FOREIGN KEY (item_id) REFERENCES public.work_items(id) ON DELETE SET NULL;


--
-- Name: pilot_sessions pilot_sessions_model_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_sessions
    ADD CONSTRAINT pilot_sessions_model_id_fkey FOREIGN KEY (model_id) REFERENCES public.ai_models(id) ON DELETE SET NULL;


--
-- Name: pilot_sessions pilot_sessions_page_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_sessions
    ADD CONSTRAINT pilot_sessions_page_id_fkey FOREIGN KEY (page_id) REFERENCES public.wiki_pages(id) ON DELETE SET NULL;


--
-- Name: pilot_sessions pilot_sessions_parent_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_sessions
    ADD CONSTRAINT pilot_sessions_parent_id_fkey FOREIGN KEY (parent_id) REFERENCES public.pilot_sessions(id) ON DELETE CASCADE;


--
-- Name: pilot_sessions pilot_sessions_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_sessions
    ADD CONSTRAINT pilot_sessions_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: pilot_task_models pilot_task_models_model_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_task_models
    ADD CONSTRAINT pilot_task_models_model_id_fkey FOREIGN KEY (model_id) REFERENCES public.ai_models(id) ON DELETE CASCADE;


--
-- Name: pilot_tool_calls pilot_tool_calls_connection_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_tool_calls
    ADD CONSTRAINT pilot_tool_calls_connection_id_fkey FOREIGN KEY (connection_id) REFERENCES public.pilot_connections(id) ON DELETE SET NULL;


--
-- Name: pilot_tool_calls pilot_tool_calls_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pilot_tool_calls
    ADD CONSTRAINT pilot_tool_calls_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.people(id) ON DELETE SET NULL;


--
-- Name: project_counters project_counters_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.project_counters
    ADD CONSTRAINT project_counters_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.projects(id) ON DELETE CASCADE;


--
-- Name: project_field_options project_field_options_field_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.project_field_options
    ADD CONSTRAINT project_field_options_field_id_fkey FOREIGN KEY (field_id) REFERENCES public.project_fields(id) ON DELETE CASCADE;


--
-- Name: project_fields project_fields_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.project_fields
    ADD CONSTRAINT project_fields_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.projects(id) ON DELETE CASCADE;


--
-- Name: project_members project_members_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.project_members
    ADD CONSTRAINT project_members_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.people(id);


--
-- Name: project_members project_members_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.project_members
    ADD CONSTRAINT project_members_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.projects(id) ON DELETE CASCADE;


--
-- Name: project_members project_members_role; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.project_members
    ADD CONSTRAINT project_members_role FOREIGN KEY (role_kind, role) REFERENCES public.roles(kind, id);


--
-- Name: project_repositories project_repositories_hook_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.project_repositories
    ADD CONSTRAINT project_repositories_hook_fkey FOREIGN KEY (host_id, repository_id) REFERENCES public.code_host_repositories(host_id, repository_id) ON DELETE CASCADE;


--
-- Name: project_repositories project_repositories_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.project_repositories
    ADD CONSTRAINT project_repositories_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.projects(id) ON DELETE CASCADE;


--
-- Name: project_states project_states_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.project_states
    ADD CONSTRAINT project_states_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.projects(id) ON DELETE CASCADE;


--
-- Name: push_devices push_devices_grant_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.push_devices
    ADD CONSTRAINT push_devices_grant_id_fkey FOREIGN KEY (grant_id) REFERENCES public.oauth_grants(id) ON DELETE CASCADE;


--
-- Name: push_devices push_devices_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.push_devices
    ADD CONSTRAINT push_devices_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.person_roles(person_id) ON DELETE CASCADE;


--
-- Name: quiet_hours quiet_hours_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.quiet_hours
    ADD CONSTRAINT quiet_hours_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.person_roles(person_id) ON DELETE CASCADE;


--
-- Name: reminder_runs reminder_runs_message_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.reminder_runs
    ADD CONSTRAINT reminder_runs_message_id_fkey FOREIGN KEY (message_id) REFERENCES public.pilot_messages(id) ON DELETE SET NULL;


--
-- Name: reminder_runs reminder_runs_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.reminder_runs
    ADD CONSTRAINT reminder_runs_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.person_roles(person_id) ON DELETE CASCADE;


--
-- Name: reminder_runs reminder_runs_reminder_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.reminder_runs
    ADD CONSTRAINT reminder_runs_reminder_id_fkey FOREIGN KEY (reminder_id) REFERENCES public.reminders(id) ON DELETE CASCADE;


--
-- Name: reminder_runs reminder_runs_request_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.reminder_runs
    ADD CONSTRAINT reminder_runs_request_id_fkey FOREIGN KEY (request_id) REFERENCES public.pilot_requests(id) ON DELETE SET NULL;


--
-- Name: reminders reminders_item_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.reminders
    ADD CONSTRAINT reminders_item_id_fkey FOREIGN KEY (item_id) REFERENCES public.work_items(id) ON DELETE SET NULL;


--
-- Name: reminders reminders_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.reminders
    ADD CONSTRAINT reminders_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.person_roles(person_id) ON DELETE CASCADE;


--
-- Name: reminders reminders_session_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.reminders
    ADD CONSTRAINT reminders_session_id_fkey FOREIGN KEY (session_id) REFERENCES public.pilot_sessions(id) ON DELETE SET NULL;


--
-- Name: role_permissions role_permissions_kind_role_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.role_permissions
    ADD CONSTRAINT role_permissions_kind_role_fkey FOREIGN KEY (kind, role) REFERENCES public.roles(kind, id) ON DELETE CASCADE;


--
-- Name: saved_view_choices saved_view_choices_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.saved_view_choices
    ADD CONSTRAINT saved_view_choices_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: saved_view_choices saved_view_choices_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.saved_view_choices
    ADD CONSTRAINT saved_view_choices_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.projects(id) ON DELETE CASCADE;


--
-- Name: saved_view_choices saved_view_choices_view_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.saved_view_choices
    ADD CONSTRAINT saved_view_choices_view_id_fkey FOREIGN KEY (view_id) REFERENCES public.saved_views(id) ON DELETE CASCADE;


--
-- Name: saved_views saved_views_owner_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.saved_views
    ADD CONSTRAINT saved_views_owner_id_fkey FOREIGN KEY (owner_id) REFERENCES public.people(id);


--
-- Name: saved_views saved_views_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.saved_views
    ADD CONSTRAINT saved_views_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.projects(id) ON DELETE CASCADE;


--
-- Name: seen_changes seen_changes_activity_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.seen_changes
    ADD CONSTRAINT seen_changes_activity_id_fkey FOREIGN KEY (activity_id) REFERENCES public.item_activities(id) ON DELETE CASCADE;


--
-- Name: seen_changes seen_changes_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.seen_changes
    ADD CONSTRAINT seen_changes_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: sign_in_identities sign_in_identities_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.sign_in_identities
    ADD CONSTRAINT sign_in_identities_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: sign_in_pauses sign_in_pauses_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.sign_in_pauses
    ADD CONSTRAINT sign_in_pauses_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: sign_in_pauses sign_in_pauses_provider_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.sign_in_pauses
    ADD CONSTRAINT sign_in_pauses_provider_id_fkey FOREIGN KEY (provider_id) REFERENCES public.sign_in_providers(id) ON DELETE CASCADE;


--
-- Name: sign_in_roles sign_in_roles_provider_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.sign_in_roles
    ADD CONSTRAINT sign_in_roles_provider_id_fkey FOREIGN KEY (provider_id) REFERENCES public.sign_in_providers(id) ON DELETE CASCADE;


--
-- Name: sign_in_roles sign_in_roles_role; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.sign_in_roles
    ADD CONSTRAINT sign_in_roles_role FOREIGN KEY (role_kind, role) REFERENCES public.roles(kind, id);


--
-- Name: sign_in_steps sign_in_steps_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.sign_in_steps
    ADD CONSTRAINT sign_in_steps_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: slack_account_challenges slack_account_challenges_one_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.slack_account_challenges
    ADD CONSTRAINT slack_account_challenges_one_fkey FOREIGN KEY (one) REFERENCES public.slack_workspace_connections(one) ON DELETE CASCADE;


--
-- Name: slack_account_challenges slack_account_challenges_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.slack_account_challenges
    ADD CONSTRAINT slack_account_challenges_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: slack_account_links slack_account_links_one_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.slack_account_links
    ADD CONSTRAINT slack_account_links_one_fkey FOREIGN KEY (one) REFERENCES public.slack_workspace_connections(one) ON DELETE CASCADE;


--
-- Name: slack_account_links slack_account_links_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.slack_account_links
    ADD CONSTRAINT slack_account_links_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: slack_comment_messages slack_comment_messages_comment_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.slack_comment_messages
    ADD CONSTRAINT slack_comment_messages_comment_id_fkey FOREIGN KEY (comment_id) REFERENCES public.item_comments(id) ON DELETE CASCADE;


--
-- Name: slack_comment_messages slack_comment_messages_one_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.slack_comment_messages
    ADD CONSTRAINT slack_comment_messages_one_fkey FOREIGN KEY (one) REFERENCES public.slack_workspace_connections(one) ON DELETE CASCADE;


--
-- Name: slack_files slack_files_actor_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.slack_files
    ADD CONSTRAINT slack_files_actor_id_fkey FOREIGN KEY (actor_id) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: slack_files slack_files_comment_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.slack_files
    ADD CONSTRAINT slack_files_comment_id_fkey FOREIGN KEY (comment_id) REFERENCES public.item_comments(id) ON DELETE CASCADE;


--
-- Name: slack_files slack_files_item_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.slack_files
    ADD CONSTRAINT slack_files_item_id_fkey FOREIGN KEY (item_id) REFERENCES public.work_items(id) ON DELETE CASCADE;


--
-- Name: slack_files slack_files_one_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.slack_files
    ADD CONSTRAINT slack_files_one_fkey FOREIGN KEY (one) REFERENCES public.slack_workspace_connections(one) ON DELETE CASCADE;


--
-- Name: slack_install_states slack_install_states_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.slack_install_states
    ADD CONSTRAINT slack_install_states_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: slack_item_action_receipts slack_item_action_receipts_one_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.slack_item_action_receipts
    ADD CONSTRAINT slack_item_action_receipts_one_fkey FOREIGN KEY (one) REFERENCES public.slack_workspace_connections(one) ON DELETE CASCADE;


--
-- Name: slack_item_messages slack_item_messages_item_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.slack_item_messages
    ADD CONSTRAINT slack_item_messages_item_id_fkey FOREIGN KEY (item_id) REFERENCES public.work_items(id) ON DELETE CASCADE;


--
-- Name: slack_item_messages slack_item_messages_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.slack_item_messages
    ADD CONSTRAINT slack_item_messages_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.person_roles(person_id) ON DELETE CASCADE;


--
-- Name: slack_sign_in_configs slack_sign_in_configs_one_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.slack_sign_in_configs
    ADD CONSTRAINT slack_sign_in_configs_one_fkey FOREIGN KEY (one) REFERENCES public.slack_workspace_connections(one) ON DELETE CASCADE;


--
-- Name: slack_sign_in_states slack_sign_in_states_one_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.slack_sign_in_states
    ADD CONSTRAINT slack_sign_in_states_one_fkey FOREIGN KEY (one) REFERENCES public.slack_sign_in_configs(one) ON DELETE CASCADE;


--
-- Name: slack_sign_in_states slack_sign_in_states_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.slack_sign_in_states
    ADD CONSTRAINT slack_sign_in_states_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: two_step_challenges two_step_challenges_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.two_step_challenges
    ADD CONSTRAINT two_step_challenges_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: two_steps two_steps_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.two_steps
    ADD CONSTRAINT two_steps_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: webhook_deliveries webhook_deliveries_activity_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.webhook_deliveries
    ADD CONSTRAINT webhook_deliveries_activity_id_fkey FOREIGN KEY (activity_id) REFERENCES public.item_activities(id) ON DELETE CASCADE;


--
-- Name: webhook_deliveries webhook_deliveries_webhook_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.webhook_deliveries
    ADD CONSTRAINT webhook_deliveries_webhook_id_fkey FOREIGN KEY (webhook_id) REFERENCES public.webhooks(id) ON DELETE CASCADE;


--
-- Name: webhook_projects webhook_projects_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.webhook_projects
    ADD CONSTRAINT webhook_projects_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.projects(id) ON DELETE CASCADE;


--
-- Name: webhook_projects webhook_projects_webhook_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.webhook_projects
    ADD CONSTRAINT webhook_projects_webhook_id_fkey FOREIGN KEY (webhook_id) REFERENCES public.webhooks(id) ON DELETE CASCADE;


--
-- Name: webhooks webhooks_owner_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.webhooks
    ADD CONSTRAINT webhooks_owner_id_fkey FOREIGN KEY (owner_id) REFERENCES public.people(id) ON DELETE CASCADE;


--
-- Name: wiki_draft_people wiki_draft_people_draft_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.wiki_draft_people
    ADD CONSTRAINT wiki_draft_people_draft_fkey FOREIGN KEY (draft) REFERENCES public.wiki_drafts(id) ON DELETE CASCADE;


--
-- Name: wiki_draft_people wiki_draft_people_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.wiki_draft_people
    ADD CONSTRAINT wiki_draft_people_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.people(id);


--
-- Name: wiki_draft_steps wiki_draft_steps_draft_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.wiki_draft_steps
    ADD CONSTRAINT wiki_draft_steps_draft_fkey FOREIGN KEY (draft) REFERENCES public.wiki_drafts(id) ON DELETE CASCADE;


--
-- Name: wiki_drafts wiki_drafts_page_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.wiki_drafts
    ADD CONSTRAINT wiki_drafts_page_id_fkey FOREIGN KEY (page_id) REFERENCES public.wiki_pages(id) ON DELETE CASCADE;


--
-- Name: wiki_files wiki_files_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.wiki_files
    ADD CONSTRAINT wiki_files_id_fkey FOREIGN KEY (id) REFERENCES public.files(id);


--
-- Name: wiki_files wiki_files_page_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.wiki_files
    ADD CONSTRAINT wiki_files_page_id_fkey FOREIGN KEY (page_id) REFERENCES public.wiki_pages(id);


--
-- Name: wiki_files wiki_files_uploaded_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.wiki_files
    ADD CONSTRAINT wiki_files_uploaded_by_fkey FOREIGN KEY (uploaded_by) REFERENCES public.people(id);


--
-- Name: wiki_pages wiki_pages_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.wiki_pages
    ADD CONSTRAINT wiki_pages_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.people(id);


--
-- Name: wiki_pages wiki_pages_deleted_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.wiki_pages
    ADD CONSTRAINT wiki_pages_deleted_by_fkey FOREIGN KEY (deleted_by) REFERENCES public.people(id);


--
-- Name: wiki_pages wiki_pages_parent_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.wiki_pages
    ADD CONSTRAINT wiki_pages_parent_id_fkey FOREIGN KEY (parent_id) REFERENCES public.wiki_pages(id);


--
-- Name: wiki_pages wiki_pages_private_to_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.wiki_pages
    ADD CONSTRAINT wiki_pages_private_to_fkey FOREIGN KEY (private_to) REFERENCES public.people(id);


--
-- Name: wiki_pages wiki_pages_updated_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.wiki_pages
    ADD CONSTRAINT wiki_pages_updated_by_fkey FOREIGN KEY (updated_by) REFERENCES public.people(id);


--
-- Name: wiki_versions wiki_versions_edited_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.wiki_versions
    ADD CONSTRAINT wiki_versions_edited_by_fkey FOREIGN KEY (edited_by) REFERENCES public.people(id);


--
-- Name: wiki_versions wiki_versions_page_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.wiki_versions
    ADD CONSTRAINT wiki_versions_page_id_fkey FOREIGN KEY (page_id) REFERENCES public.wiki_pages(id) ON DELETE CASCADE;


--
-- Name: wiki_versions wiki_versions_private_to_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.wiki_versions
    ADD CONSTRAINT wiki_versions_private_to_fkey FOREIGN KEY (private_to) REFERENCES public.people(id);


--
-- Name: work_items work_items_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.work_items
    ADD CONSTRAINT work_items_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.people(id);


--
-- Name: work_items work_items_project_id_cycle_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.work_items
    ADD CONSTRAINT work_items_project_id_cycle_id_fkey FOREIGN KEY (project_id, cycle_id) REFERENCES public.cycles(project_id, id);


--
-- Name: work_items work_items_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.work_items
    ADD CONSTRAINT work_items_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.projects(id) ON DELETE CASCADE;


--
-- Name: work_items work_items_project_id_module_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.work_items
    ADD CONSTRAINT work_items_project_id_module_id_fkey FOREIGN KEY (project_id, module_id) REFERENCES public.modules(project_id, id);


--
-- Name: work_items work_items_project_id_state_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.work_items
    ADD CONSTRAINT work_items_project_id_state_id_fkey FOREIGN KEY (project_id, state_id) REFERENCES public.project_states(project_id, id);


--
-- PostgreSQL database dump complete
--

\unrestrict EtoFLLeS5zn2yyWoxFFKzdU4kLXLN0GvifuLtmIvFiAU4elPlMWrZeK4UucWLja

