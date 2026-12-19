-- description: The functions and triggers of code hosts, their repositories and what links them to items
-- migrate: up
CREATE OR REPLACE FUNCTION forget_code_host() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 DELETE FROM code_host_items WHERE host=OLD.id::text;
 RETURN NULL;
END;
$$;

CREATE OR REPLACE TRIGGER forget_code_host AFTER DELETE ON code_hosts FOR EACH ROW EXECUTE FUNCTION forget_code_host();

CREATE OR REPLACE FUNCTION host_bot(which text) RETURNS uuid
    LANGUAGE plpgsql
    AS $$
DECLARE named text; sort text; bot uuid;
BEGIN
 SELECT s.name,s.kind INTO named,sort FROM code_host_sites s WHERE s.kind=which;
 IF named IS NULL THEN
  SELECT h.name,h.kind INTO named,sort FROM code_hosts h WHERE h.id::text=which;
  IF named IS NULL THEN
   SELECT b.person_id INTO bot FROM code_host_bots b WHERE b.host=which;
   RETURN bot;
  END IF;
 END IF;
 SELECT b.person_id INTO bot FROM code_host_bots b WHERE b.host=which;
 IF bot IS NULL THEN
  -- A bot from before a way back keeps its history. Its address was made when kam still had a workspace,
  -- named default, so the same text finds it.
  UPDATE people SET active=true,name=named WHERE email='host-'||md5('default/'||which)||'@bot.invalid' AND kind='bot' RETURNING id INTO bot;
  IF bot IS NULL THEN
   INSERT INTO people(id,email,name,machine,kind) VALUES (gen_random_uuid(),'host-'||md5('default/'||which)||'@bot.invalid',named,true,'bot')
   RETURNING id INTO bot;
  END IF;
  INSERT INTO code_host_bots(host,kind,person_id) VALUES (which,sort,bot);
 ELSE
  UPDATE people SET name=named WHERE id=bot AND name<>named;
 END IF;
 RETURN bot;
END $$;

CREATE OR REPLACE FUNCTION host_on(which text) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM code_host_sites s WHERE s.kind=which AND s.installation_id IS NOT NULL)
  OR EXISTS(SELECT 1 FROM code_hosts h WHERE h.id::text=which)
$$;

CREATE OR REPLACE FUNCTION record_code_link_change() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 IF TG_OP='INSERT' OR OLD.dismissed IS DISTINCT FROM NEW.dismissed THEN
  INSERT INTO item_code_activity(item_id,host,repository_id,number,actor,automatic,linked)
  VALUES(NEW.item_id,NEW.host,NEW.repository_id,NEW.number,NEW.changed_by,NEW.changed_by IS NULL,NOT NEW.dismissed);
 END IF;
 RETURN NEW;
END;
$$;

CREATE OR REPLACE TRIGGER code_link_change AFTER INSERT OR UPDATE OF dismissed ON item_code_links FOR EACH ROW EXECUTE FUNCTION record_code_link_change();

-- migrate: down
DROP TRIGGER IF EXISTS forget_code_host ON code_hosts;
DROP TRIGGER IF EXISTS code_link_change ON item_code_links;
DROP FUNCTION IF EXISTS forget_code_host;
DROP FUNCTION IF EXISTS host_bot;
DROP FUNCTION IF EXISTS host_on;
DROP FUNCTION IF EXISTS record_code_link_change;
