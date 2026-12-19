-- description: A code host that goes away retires its bot, and a host that comes back gets a new one
-- migrate: up
-- A retired bot keeps its row, so its account still shows whose bot it was; only one bot per host is current.
ALTER TABLE code_host_bots ADD COLUMN retired_at timestamp with time zone;
ALTER TABLE code_host_bots DROP CONSTRAINT code_host_bots_pkey;
CREATE UNIQUE INDEX code_host_bots_current ON code_host_bots (host) WHERE retired_at IS NULL;

-- The bot can no longer act or sign in, and gives up its address, so a host that comes back gets a new bot.
CREATE OR REPLACE FUNCTION retire_host_bot(which text) RETURNS void
    LANGUAGE sql
    AS $$
 WITH gone AS (UPDATE code_host_bots SET retired_at=now() WHERE host=which AND retired_at IS NULL RETURNING person_id)
 UPDATE people u SET active=false,email='host-retired-'||u.id||'@bot.invalid' FROM gone WHERE u.id=gone.person_id;
$$;

CREATE OR REPLACE FUNCTION forget_code_host() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 DELETE FROM code_host_items WHERE host=OLD.id::text;
 PERFORM retire_host_bot(OLD.id::text);
 RETURN NULL;
END;
$$;

-- A host reached through an app goes away with its app.
CREATE OR REPLACE FUNCTION retire_app_host_bot() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 PERFORM retire_host_bot(h.id::text) FROM code_hosts h WHERE h.app AND h.kind=OLD.kind;
 RETURN NULL;
END;
$$;

CREATE OR REPLACE TRIGGER retire_app_host_bot AFTER DELETE ON code_host_sites FOR EACH ROW EXECUTE FUNCTION retire_app_host_bot();

-- Every host is a row in code_hosts, so the name comes from there.
CREATE OR REPLACE FUNCTION host_bot(which text) RETURNS uuid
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

-- migrate: down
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

DROP TRIGGER IF EXISTS retire_app_host_bot ON code_host_sites;
DROP FUNCTION IF EXISTS retire_app_host_bot();

CREATE OR REPLACE FUNCTION forget_code_host() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 DELETE FROM code_host_items WHERE host=OLD.id::text;
 RETURN NULL;
END;
$$;

DROP FUNCTION IF EXISTS retire_host_bot(text);

-- Retired bots stay inactive people; only their rows go.
DELETE FROM code_host_bots WHERE retired_at IS NOT NULL;
DROP INDEX IF EXISTS code_host_bots_current;
ALTER TABLE code_host_bots ADD PRIMARY KEY (host);
ALTER TABLE code_host_bots DROP COLUMN retired_at;
