-- description: Sealed secrets of code hosts are in sealed_ columns
-- migrate: up
ALTER TABLE code_hosts RENAME COLUMN encrypted_token TO sealed_token;
ALTER TABLE code_hosts RENAME COLUMN encrypted_secret TO sealed_secret;
ALTER TABLE code_host_accounts RENAME COLUMN encrypted_token TO sealed_token;

CREATE OR REPLACE FUNCTION keep_app_host() RETURNS trigger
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
-- migrate: down
CREATE OR REPLACE FUNCTION keep_app_host() RETURNS trigger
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

ALTER TABLE code_host_accounts RENAME COLUMN sealed_token TO encrypted_token;
ALTER TABLE code_hosts RENAME COLUMN sealed_secret TO encrypted_secret;
ALTER TABLE code_hosts RENAME COLUMN sealed_token TO encrypted_token;
