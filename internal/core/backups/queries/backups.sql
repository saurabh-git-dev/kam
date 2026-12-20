-- name: BackupSettings :one
SELECT database_on,database_every_hours,keep_by,keep_days,keep_count,files_on,files_every_hours,files_same_storage,
 sealed_passphrase,changed_at FROM backup_settings;

-- name: SaveBackupSettings :exec
-- A passphrase that is not given stays as it is.
UPDATE backup_settings SET database_on=sqlc.arg(database_on),database_every_hours=sqlc.arg(database_every_hours),
 keep_by=sqlc.arg(keep_by),keep_days=sqlc.arg(keep_days),keep_count=sqlc.arg(keep_count),files_on=sqlc.arg(files_on),
 files_every_hours=sqlc.arg(files_every_hours),files_same_storage=sqlc.arg(files_same_storage),
 sealed_passphrase=coalesce(sqlc.narg(sealed_passphrase)::bytea,sealed_passphrase),changed_at=now();

-- name: BackupStorages :many
SELECT purpose,endpoint,bucket,region,prefix,addressing,access_key,sealed_secret FROM backup_storages ORDER BY purpose;

-- name: SaveBackupStorage :exec
-- A secret key that is not given stays as it is.
INSERT INTO backup_storages(purpose,endpoint,bucket,region,prefix,addressing,access_key,sealed_secret)
VALUES(sqlc.arg(purpose),sqlc.arg(endpoint),sqlc.arg(bucket),sqlc.arg(region),sqlc.arg(prefix),sqlc.arg(addressing),sqlc.arg(access_key),
 coalesce(sqlc.narg(sealed_secret)::bytea,(SELECT b.sealed_secret FROM backup_storages b WHERE b.purpose=sqlc.arg(purpose)),''::bytea))
ON CONFLICT(purpose) DO UPDATE SET endpoint=excluded.endpoint,bucket=excluded.bucket,region=excluded.region,prefix=excluded.prefix,
 addressing=excluded.addressing,access_key=excluded.access_key,sealed_secret=coalesce(sqlc.narg(sealed_secret)::bytea,backup_storages.sealed_secret);

-- name: RemoveBackupStorage :exec
DELETE FROM backup_storages WHERE purpose=$1;

-- name: BackupRuns :many
SELECT kind,started_at,finished_at,ok_at,error,detail,requested_at FROM backup_runs ORDER BY kind;

-- name: ClaimBackupRun :execrows
-- Takes the run when it was asked for or is due. A run that started hours ago and never finished was lost with its process.
UPDATE backup_runs r SET started_at=now(),requested_at=NULL FROM backup_settings s
WHERE r.kind=sqlc.arg(kind)::text
 AND (r.started_at IS NULL OR r.finished_at>=r.started_at OR r.started_at<now()-interval '6 hours')
 AND (r.requested_at IS NOT NULL OR (CASE WHEN r.kind='database' THEN s.database_on ELSE s.files_on END
  AND (r.started_at IS NULL OR r.started_at<=now()-make_interval(hours=>CASE WHEN r.kind='database' THEN s.database_every_hours ELSE s.files_every_hours END))));

-- name: FinishBackupRun :exec
UPDATE backup_runs SET finished_at=now(),ok_at=CASE WHEN sqlc.arg(error)::text='' THEN now() ELSE ok_at END,
 error=sqlc.arg(error)::text,detail=sqlc.arg(detail)::text,notified_at=CASE WHEN sqlc.arg(error)::text='' THEN NULL ELSE notified_at END
WHERE kind=sqlc.arg(kind)::text;

-- name: RequestBackupRun :exec
UPDATE backup_runs SET requested_at=now() WHERE kind=$1;

-- name: OverdueBackups :many
-- Backups that are on but have not gone well for a day past their schedule, for example because kam was off.
SELECT r.kind,r.ok_at FROM backup_runs r CROSS JOIN backup_settings s
WHERE CASE WHEN r.kind='database' THEN s.database_on ELSE s.files_on END
 AND greatest(r.ok_at,s.changed_at)<now()-interval '1 day'-make_interval(hours=>CASE WHEN r.kind='database' THEN s.database_every_hours ELSE s.files_every_hours END);

-- name: TakeBackupNotice :execrows
-- True at most once a day for each kind, so a failing backup does not send a message every round.
UPDATE backup_runs SET notified_at=now() WHERE kind=$1 AND (notified_at IS NULL OR notified_at<now()-interval '1 day');

-- name: NoteFilesGone :exec
INSERT INTO missing_backup_files(key) SELECT unnest(sqlc.arg(keys)::text[]) ON CONFLICT DO NOTHING;

-- name: ForgetFilesGone :exec
DELETE FROM missing_backup_files WHERE key=ANY(sqlc.arg(keys)::text[]);

-- name: FilesGoneBefore :many
SELECT key FROM missing_backup_files WHERE gone_at<now()-make_interval(days=>sqlc.arg(days)::int) ORDER BY key LIMIT 1000;

-- name: BackupSummary :one
-- What a backup holds, for the check before a restore.
SELECT (SELECT count(*) FROM people WHERE kind='person' AND deleted_at IS NULL)::bigint AS people,
 (SELECT count(*) FROM projects)::bigint AS projects,
 (SELECT count(*) FROM work_items)::bigint AS items,
 (SELECT count(*) FROM wiki_pages)::bigint AS wiki_pages,
 ((SELECT count(*) FROM item_attachments)+(SELECT count(*) FROM wiki_files))::bigint AS files,
 (SELECT name FROM instance_settings)::text AS instance_name;

-- name: BackupFileSample :many
-- A few stored files, to see whether the file storage of the server that restores has them.
SELECT id::text FROM (SELECT id FROM item_attachments UNION ALL SELECT id FROM wiki_files) f ORDER BY random() LIMIT 20;

-- name: BackupSignIn :one
-- The ways people sign in that may not work on another server.
SELECT s.two_step_required,s.root_two_step,s.step_email,
 (SELECT count(*) FROM passkeys)::bigint AS passkeys,
 (SELECT count(*) FROM two_steps WHERE confirmed OR email)::bigint AS two_steps,
 coalesce((SELECT array_agg(p.name ORDER BY p.name) FROM two_steps t JOIN people p ON p.id=t.person_id
  JOIN members m ON m.person_id=p.id AND m.role='root'
  WHERE t.email AND NOT t.confirmed AND p.active),'{}')::text[] AS root_email_only
FROM instance_settings s;

-- name: BackupProviders :many
SELECT id,name,kind,issuer,(cardinality(required_roles)>0)::boolean AS required FROM sign_in_providers WHERE enabled ORDER BY name;

-- name: PutAdminNotice :exec
INSERT INTO admin_notices(kind,title,body,link) VALUES($1,$2,$3,$4)
ON CONFLICT(kind) WHERE dismissed_at IS NULL DO UPDATE SET title=excluded.title,body=excluded.body,link=excluded.link,at=now();

-- name: SettleAdminNotice :exec
-- The problem went away by itself.
UPDATE admin_notices SET dismissed_at=now() WHERE kind=$1 AND dismissed_at IS NULL;

-- name: RootEmails :many
SELECT p.email FROM members m JOIN people p ON p.id=m.person_id
WHERE m.role='root' AND p.active AND NOT p.machine ORDER BY p.email;

-- name: PauseProviders :exec
WITH off AS (UPDATE sign_in_providers SET enabled=false,changed_at=now() WHERE enabled RETURNING id)
INSERT INTO sign_in_pauses(kind,provider_id) SELECT 'provider',id FROM off;

-- name: PausePasskeys :exec
WITH off AS (DELETE FROM passkeys RETURNING *)
INSERT INTO sign_in_pauses(kind,person_id,data) SELECT 'passkey',off.person_id,to_jsonb(off) FROM off;

-- name: PauseTwoSteps :exec
WITH rules AS (
 INSERT INTO sign_in_pauses(kind,data) SELECT 'rules',jsonb_build_object('twoStepRequired',two_step_required,'rootTwoStep',root_two_step)
 FROM instance_settings WHERE two_step_required OR root_two_step
), plain AS (
 UPDATE instance_settings SET two_step_required=false,root_two_step=false
), off AS (DELETE FROM two_steps RETURNING *)
INSERT INTO sign_in_pauses(kind,person_id,data) SELECT 'two_step',off.person_id,to_jsonb(off) FROM off;

-- name: PausedSignIn :many
SELECT s.id,s.kind,s.paused_at,coalesce(p.name,'')::text AS person,coalesce(o.name,'')::text AS provider
FROM sign_in_pauses s LEFT JOIN people p ON p.id=s.person_id LEFT JOIN sign_in_providers o ON o.id=s.provider_id
ORDER BY s.kind,p.name,o.name,s.id;

-- name: TakePausedSignIn :many
-- Everything of one kind, or one provider, to turn on again.
DELETE FROM sign_in_pauses WHERE kind=sqlc.arg(kind)::text AND (sqlc.narg(id)::bigint IS NULL OR id=sqlc.narg(id)::bigint)
RETURNING kind,provider_id,data;

-- name: ResumeProvider :exec
UPDATE sign_in_providers SET enabled=true,changed_at=now() WHERE id=$1;

-- name: ResumePasskey :exec
INSERT INTO passkeys SELECT (jsonb_populate_record(NULL::passkeys,sqlc.arg(data)::jsonb)).* ON CONFLICT DO NOTHING;

-- name: ResumeTwoStep :exec
-- Someone who set up two-step sign-in again in the meantime keeps the new one.
INSERT INTO two_steps SELECT (jsonb_populate_record(NULL::two_steps,sqlc.arg(data)::jsonb)).* ON CONFLICT DO NOTHING;

-- name: ResumeRules :exec
UPDATE instance_settings SET two_step_required=two_step_required OR (sqlc.arg(data)::jsonb->>'twoStepRequired')::boolean,
 root_two_step=root_two_step OR (sqlc.arg(data)::jsonb->>'rootTwoStep')::boolean;

-- name: SettleRestoredRuns :exec
-- A backup is made while its own run is open. After a restore of it, that run counts as done at the time it was made.
UPDATE backup_runs SET finished_at=sqlc.arg(made_at)::timestamptz,ok_at=greatest(ok_at,sqlc.arg(made_at)::timestamptz),error='',requested_at=NULL
WHERE kind='database' AND started_at IS NOT NULL AND (finished_at IS NULL OR finished_at<started_at);
