-- Prepares a database at the migrations before the fold (core 0064, slack 0008, github 0006) for
-- kam migration rebase: it deletes the rows the fold's migrations no longer make. Run it once, on a backed-up database,
-- with psql -v ON_ERROR_STOP=1 -f scripts/fold-prepare.sql, then kam migration rebase. It goes at the v1 release, with
-- the fold.
BEGIN;

DO $$
BEGIN
  IF (SELECT max(number) FROM schema_history WHERE owner = 'core') IS DISTINCT FROM 64
    OR coalesce((SELECT max(number) FROM schema_history WHERE owner = 'slack'), 8) <> 8
    OR coalesce((SELECT max(number) FROM schema_history WHERE owner = 'github'), 6) <> 6 THEN
    RAISE EXCEPTION 'this database is not at core 0064, slack 0008 and github 0006: bring it there first';
  END IF;
END
$$;

-- No permission check asks for it any more.
DELETE FROM role_permissions WHERE permission = 'apps.manage';

COMMIT;
