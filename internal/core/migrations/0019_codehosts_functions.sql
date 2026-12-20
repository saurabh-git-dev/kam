-- description: The functions and triggers of code hosts, their repositories and what links them to items
-- migrate: up
CREATE FUNCTION forget_code_host() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 DELETE FROM code_host_objects WHERE host=OLD.id::text;
 PERFORM retire_host_bot(OLD.id::text);
 RETURN NULL;
END;
$$;

CREATE FUNCTION host_bot(which text) RETURNS uuid
    LANGUAGE plpgsql
    AS $$
DECLARE named text; sort text; bot uuid;
BEGIN
 SELECT h.name,h.kind INTO named,sort FROM code_hosts h WHERE h.id::text=which;
 SELECT b.person_id INTO bot FROM code_host_bots b WHERE b.host=which AND b.retired_at IS NULL;
 IF named IS NULL THEN
  RETURN bot;
 END IF;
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

CREATE FUNCTION host_on(which text) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM code_hosts h WHERE h.id::text=which
  AND (NOT h.app OR EXISTS(SELECT 1 FROM code_host_sites s WHERE s.kind=h.kind AND s.installation_id IS NOT NULL)))
$$;

CREATE FUNCTION keep_app_host() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 UPDATE code_hosts SET address=NEW.address WHERE app AND kind=NEW.kind;
 IF NOT FOUND THEN
  INSERT INTO code_hosts(id,kind,name,address,login,encrypted_token,encrypted_secret,app)
  VALUES (gen_random_uuid(),NEW.kind,NEW.name,NEW.address,'','\x','\x',true);
 END IF;
 RETURN NULL;
END $$;

CREATE FUNCTION retire_app_host_bot() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 PERFORM retire_host_bot(h.id::text) FROM code_hosts h WHERE h.app AND h.kind=OLD.kind;
 RETURN NULL;
END;
$$;

CREATE FUNCTION retire_host_bot(which text) RETURNS void
    LANGUAGE sql
    AS $$
 WITH gone AS (UPDATE code_host_bots SET retired_at=now() WHERE host=which AND retired_at IS NULL RETURNING person_id)
 UPDATE people u SET active=false,email='host-retired-'||u.id||'@bot.invalid' FROM gone WHERE u.id=gone.person_id;
$$;

CREATE TRIGGER forget_code_host AFTER DELETE ON code_hosts FOR EACH ROW EXECUTE FUNCTION forget_code_host();

CREATE TRIGGER keep_app_host AFTER INSERT OR UPDATE OF address ON code_host_sites FOR EACH ROW EXECUTE FUNCTION keep_app_host();

CREATE TRIGGER retire_app_host_bot AFTER DELETE ON code_host_sites FOR EACH ROW EXECUTE FUNCTION retire_app_host_bot();

-- migrate: down
DROP TRIGGER forget_code_host ON code_hosts;
DROP TRIGGER keep_app_host ON code_host_sites;
DROP TRIGGER retire_app_host_bot ON code_host_sites;
DROP FUNCTION forget_code_host(),
 host_bot(text),
 host_on(text),
 keep_app_host(),
 retire_app_host_bot(),
 retire_host_bot(text);
