-- description: The bot of a code host is a row of bots, and code_host_bots goes
-- migrate: up
CREATE OR REPLACE FUNCTION host_bot(which text) RETURNS uuid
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
  -- A bot from before a way back keeps its history. Its address was made when kam still had a workspace,
  -- named default, so the same text finds it.
  UPDATE people SET active=true,name=named WHERE email='host-'||md5('default/'||which)||'@bot.invalid' AND kind='bot' RETURNING id INTO bot;
  IF bot IS NULL THEN
   INSERT INTO people(id,email,name,machine,kind) VALUES (gen_random_uuid(),'host-'||md5('default/'||which)||'@bot.invalid',named,true,'bot')
   RETURNING id INTO bot;
  END IF;
  INSERT INTO bots(key,connection,person_id) VALUES (sort,which,bot);
 ELSE
  UPDATE people SET name=named WHERE id=bot AND name<>named;
 END IF;
 RETURN bot;
END $$;

CREATE OR REPLACE FUNCTION retire_host_bot(which text) RETURNS void
    LANGUAGE sql
    AS $$
 WITH gone AS (UPDATE bots SET retired_at=now() WHERE connection=which AND retired_at IS NULL RETURNING person_id)
 UPDATE people u SET active=false,email='host-retired-'||u.id||'@bot.invalid' FROM gone WHERE u.id=gone.person_id;
$$;

DROP TABLE code_host_bots;

-- migrate: down
CREATE TABLE code_host_bots (
    host text NOT NULL,
    kind text NOT NULL,
    person_id uuid NOT NULL,
    may_comment boolean DEFAULT false NOT NULL,
    mentionable boolean DEFAULT false NOT NULL,
    retired_at timestamp with time zone,
    CONSTRAINT code_host_bots_check CHECK (((NOT mentionable) OR may_comment)),
    CONSTRAINT code_host_bots_person_id_key UNIQUE (person_id),
    CONSTRAINT code_host_bots_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id)
);
CREATE UNIQUE INDEX code_host_bots_current ON code_host_bots (host) WHERE (retired_at IS NULL);
INSERT INTO code_host_bots(host,kind,person_id,may_comment,retired_at)
SELECT b.connection,b.key,b.person_id,true,b.retired_at FROM bots b WHERE b.connection IS NOT NULL;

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

CREATE OR REPLACE FUNCTION retire_host_bot(which text) RETURNS void
    LANGUAGE sql
    AS $$
 WITH gone AS (UPDATE code_host_bots SET retired_at=now() WHERE host=which AND retired_at IS NULL RETURNING person_id)
 UPDATE people u SET active=false,email='host-retired-'||u.id||'@bot.invalid' FROM gone WHERE u.id=gone.person_id;
$$;
