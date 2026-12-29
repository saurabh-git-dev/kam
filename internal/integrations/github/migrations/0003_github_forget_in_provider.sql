-- description: GitHub forgets a deleted person when core asks its provider, no longer by a trigger on people
-- needs: core/0050_ai_model_compact_at
-- migrate: up
DROP TRIGGER github_forget_person ON people;
DROP FUNCTION github_forget_person();

-- migrate: down
CREATE FUNCTION github_forget_person() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 DELETE FROM github_accounts WHERE person_id=NEW.id;
 DELETE FROM github_account_states WHERE person_id=NEW.id;
 DELETE FROM github_app_registration_states WHERE actor=NEW.id;
 RETURN NULL;
END $$;

CREATE TRIGGER github_forget_person AFTER UPDATE OF deleted_at ON people FOR EACH ROW WHEN (((old.deleted_at IS NULL) AND (new.deleted_at IS NOT NULL))) EXECUTE FUNCTION github_forget_person();
