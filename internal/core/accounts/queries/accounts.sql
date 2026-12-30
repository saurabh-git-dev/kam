-- name: SecondSteps :one
SELECT p.name,p.email AS address,coalesce(m.role,'')::text AS role,coalesce(t.confirmed,false)::boolean AS app,coalesce(t.email,false)::boolean AS email,
 (SELECT count(*) FROM passkeys k WHERE k.person_id=p.id)::int AS passkeys,coalesce(t.prefer,'')::text AS prefer,
 coalesce(cardinality(t.recovery),0)::int AS recovery_left,coalesce(t.sealed_secret,'')::bytea AS sealed_secret
FROM people p LEFT JOIN two_steps t ON t.person_id=p.id LEFT JOIN person_roles m ON m.person_id=p.id
WHERE p.id=sqlc.arg(person_id)::uuid;

-- name: LockTwoStep :exec
-- Two removals at once must not both leave the other step as the last one.
SELECT id FROM people WHERE id=sqlc.arg(person_id)::uuid FOR UPDATE;

-- name: SealedAppSteps :many
SELECT person_id,sealed_secret FROM two_steps WHERE confirmed;

-- name: SealedProviderSecrets :many
SELECT id,name,sealed_secret FROM sign_in_providers WHERE length(sealed_secret)>0;

-- name: StartTwoStep :execrows
-- Changes nothing while an app is on. That has to be removed first.
INSERT INTO two_steps(person_id,sealed_secret) VALUES(sqlc.arg(person_id)::uuid,sqlc.arg(sealed_secret)::bytea)
ON CONFLICT(person_id) DO UPDATE SET sealed_secret=excluded.sealed_secret WHERE NOT two_steps.confirmed;

-- name: UseCode :execrows
UPDATE two_steps SET last_step=sqlc.arg(step)::bigint WHERE person_id=sqlc.arg(person_id)::uuid AND confirmed AND last_step<sqlc.arg(step)::bigint;

-- name: ConfirmTwoStep :execrows
UPDATE two_steps SET confirmed=true,last_step=sqlc.arg(step)::bigint
WHERE person_id=sqlc.arg(person_id)::uuid AND NOT confirmed AND sealed_secret=sqlc.arg(sealed_secret)::bytea;

-- name: RemoveAppStep :exec
UPDATE two_steps SET confirmed=false,sealed_secret=NULL,last_step=0 WHERE person_id=sqlc.arg(person_id)::uuid;

-- name: TurnOnEmailStep :exec
INSERT INTO two_steps(person_id,email) VALUES(sqlc.arg(person_id)::uuid,true) ON CONFLICT(person_id) DO UPDATE SET email=true;

-- name: TurnOffEmailStep :exec
UPDATE two_steps SET email=false WHERE person_id=sqlc.arg(person_id)::uuid;

-- name: PreferStep :exec
INSERT INTO two_steps(person_id,prefer) VALUES(sqlc.arg(person_id)::uuid,sqlc.arg(prefer)::text) ON CONFLICT(person_id) DO UPDATE SET prefer=excluded.prefer;

-- name: UseRecoveryCode :execrows
UPDATE two_steps SET recovery=array_remove(recovery,sqlc.arg(code)::bytea)
WHERE person_id=sqlc.arg(person_id)::uuid AND sqlc.arg(code)::bytea=ANY(recovery);

-- name: SetRecoveryCodes :exec
INSERT INTO two_steps(person_id,recovery) VALUES(sqlc.arg(person_id)::uuid,sqlc.arg(recovery)::bytea[]) ON CONFLICT(person_id) DO UPDATE SET recovery=excluded.recovery;

-- name: RemoveTwoStep :execrows
WITH k AS (DELETE FROM passkeys WHERE person_id=sqlc.arg(person_id)::uuid),
 c AS (DELETE FROM two_step_challenges WHERE person_id=sqlc.arg(person_id)::uuid)
DELETE FROM two_steps WHERE person_id=sqlc.arg(person_id)::uuid;

-- name: Passkeys :many
SELECT id,name,credential,created_at,used_at FROM passkeys WHERE person_id=sqlc.arg(person_id)::uuid ORDER BY created_at,id;

-- name: AddPasskey :one
INSERT INTO passkeys(person_id,name,credential_id,credential) VALUES(sqlc.arg(person_id)::uuid,sqlc.arg(name)::text,sqlc.arg(credential_id)::bytea,sqlc.arg(credential)::jsonb)
ON CONFLICT(credential_id) DO NOTHING RETURNING id;

-- name: PasskeyUsed :exec
UPDATE passkeys SET credential=sqlc.arg(credential)::jsonb,used_at=now() WHERE person_id=sqlc.arg(person_id)::uuid AND credential_id=sqlc.arg(credential_id)::bytea;

-- name: RemovePasskey :one
DELETE FROM passkeys WHERE id=sqlc.arg(id)::uuid AND person_id=sqlc.arg(person_id)::uuid RETURNING name;

-- name: NewMailCode :execrows
-- One message every 30 seconds is enough.
INSERT INTO two_step_challenges(person_id,kind,data) VALUES(sqlc.arg(person_id)::uuid,'email',sqlc.arg(data)::bytea)
ON CONFLICT(person_id,kind) DO UPDATE SET data=excluded.data,created_at=now(),expires_at=excluded.expires_at WHERE two_step_challenges.created_at<now()-interval '30 seconds';

-- name: UseMailCode :execrows
DELETE FROM two_step_challenges WHERE person_id=sqlc.arg(person_id)::uuid AND kind='email' AND data=sqlc.arg(data)::bytea AND expires_at>now();

-- name: SaveChallenge :exec
INSERT INTO two_step_challenges(person_id,kind,data) VALUES(sqlc.arg(person_id)::uuid,sqlc.arg(kind)::text,sqlc.arg(data)::bytea)
ON CONFLICT(person_id,kind) DO UPDATE SET data=excluded.data,created_at=now(),expires_at=excluded.expires_at;

-- name: TakeChallenge :one
DELETE FROM two_step_challenges WHERE person_id=sqlc.arg(person_id)::uuid AND kind=sqlc.arg(kind)::text AND expires_at>now() RETURNING data;

-- name: AddSignInStep :exec
INSERT INTO sign_in_steps(token_hash,person_id) VALUES(sqlc.arg(token_hash)::bytea,sqlc.arg(person_id)::uuid);

-- name: SignInStep :one
SELECT p.id FROM sign_in_steps t JOIN people p ON p.id=t.person_id WHERE t.token_hash=sqlc.arg(token_hash)::bytea AND t.expires_at>now() AND p.active;

-- name: DropSignInSteps :exec
DELETE FROM sign_in_steps WHERE person_id=sqlc.arg(person_id)::uuid;

-- name: PersonHasPassword :one
SELECT (password_hash IS NOT NULL)::boolean FROM people WHERE id=sqlc.arg(id)::uuid;

-- name: PersonPassword :one
SELECT password_hash FROM people WHERE id=sqlc.arg(id)::uuid;

-- name: PersonForReset :one
-- Nobody who may only sign in through a provider gets a password this way, and one message every two minutes is enough.
SELECT id,name,email FROM people p WHERE (email=sqlc.arg(login)::text OR username=sqlc.arg(login)::text) AND active AND NOT machine
 AND password_allowed
 AND NOT EXISTS(SELECT 1 FROM password_links l WHERE l.person_id=p.id AND l.by_email AND l.created_at>now()-interval '2 minutes');

-- name: TakeWelcome :one
-- Nobody is welcomed twice: only the first to ask gets the person.
UPDATE people SET welcomed_at=now() WHERE id=sqlc.arg(id)::uuid AND welcomed_at IS NULL AND kind='person' RETURNING name,email;

-- name: AddEmailLink :exec
INSERT INTO password_links(token_hash,person_id,expires_at,by_email) VALUES(sqlc.arg(token_hash)::bytea,sqlc.arg(person_id)::uuid,now()+sqlc.arg(minutes)::int*interval '1 minute',true);

-- name: OAuthApp :one
-- A stopped app is one that the rules, or the role of its owner, do not allow now.
SELECT a.id,a.kind,a.name,a.redirects,a.rights,a.machine_id,a.owner_id,
 (CASE a.kind WHEN 'address' THEN NOT (SELECT mcp FROM instance_settings)
 WHEN 'registered' THEN NOT (SELECT own_apps FROM instance_settings) OR a.owner_id IS NOT NULL AND NOT EXISTS(SELECT 1 FROM people o JOIN person_roles w ON w.person_id=o.id
  JOIN role_permissions r ON r.kind='instance' AND r.role=w.role AND r.permission IN ('*','apps.create') WHERE o.id=a.owner_id AND o.active) ELSE false END)::boolean AS stopped,
 EXISTS(SELECT 1 FROM oauth_secrets s WHERE s.app_id=a.id)::boolean AS has_secret,
 EXISTS(SELECT 1 FROM oauth_secrets s WHERE s.app_id=a.id AND s.hash=sqlc.arg(secret_hash)::bytea AND (s.expires_at IS NULL OR s.expires_at>now()))::boolean AS secret_right
FROM oauth_apps a WHERE a.id=sqlc.arg(id)::text AND (a.ends_at IS NULL OR a.ends_at>now());

-- name: StartGrant :one
INSERT INTO oauth_grants(app_id,person_id,rights,only_mcp,device) VALUES(sqlc.arg(app_id)::text,sqlc.arg(person_id)::uuid,coalesce(sqlc.narg(rights)::text[],'{}'),sqlc.arg(only_mcp)::boolean,sqlc.narg(device)::text) RETURNING id;

-- name: StartProviderGrant :one
INSERT INTO oauth_grants(app_id,person_id,provider_id,provider_session,sealed_id_token,sealed_refresh_token,provider_checked_at,device)
VALUES(sqlc.arg(app_id)::text,sqlc.arg(person_id)::uuid,sqlc.arg(provider_id)::uuid,nullif(sqlc.arg(provider_session)::text,''),sqlc.narg(sealed_id_token)::bytea,sqlc.narg(sealed_refresh_token)::bytea,now(),sqlc.narg(device)::text) RETURNING id;

-- name: EndWebGrant :one
-- Ends the web session and tells which provider it came from, if that provider signs out there as well.
DELETE FROM oauth_grants g USING oauth_tokens t WHERE t.grant_id=g.id AND t.token_hash=sqlc.arg(token_hash)::bytea AND g.app_id=sqlc.arg(app_id)::text
RETURNING coalesce((SELECT p.id FROM sign_in_providers p WHERE p.id=g.provider_id AND p.enabled AND p.sign_out_there),'00000000-0000-0000-0000-000000000000')::uuid AS provider_id,g.sealed_id_token;

-- name: ClaimProviderCheck :one
-- Takes the turn to ask the provider about a web session that follows its session. One renewal at a time does, so a refresh
-- token that the provider replaces is never used twice.
UPDATE oauth_grants g SET provider_checked_at=now() FROM sign_in_providers p
WHERE g.id=sqlc.arg(id)::uuid AND p.id=g.provider_id AND p.enabled AND p.follow_session AND g.sealed_refresh_token IS NOT NULL
 AND (g.provider_checked_at IS NULL OR g.provider_checked_at<now()-interval '1 minute')
RETURNING g.provider_id::uuid AS provider_id,g.person_id,g.sealed_refresh_token;

-- name: SetProviderTokens :exec
UPDATE oauth_grants SET sealed_refresh_token=coalesce(sqlc.narg(sealed_refresh_token)::bytea,sealed_refresh_token),sealed_id_token=coalesce(sqlc.narg(sealed_id_token)::bytea,sealed_id_token) WHERE id=sqlc.arg(id)::uuid;

-- name: GrantSignOut :one
SELECT p.id,p.name FROM oauth_grants g JOIN sign_in_providers p ON p.id=g.provider_id WHERE g.id=sqlc.arg(id)::uuid AND p.enabled AND p.sign_out_there;

-- name: EndProviderSessions :execrows
-- The provider signed someone out: by its session, or else all of the person's sessions from it.
DELETE FROM oauth_grants g WHERE g.provider_id=sqlc.arg(provider_id)::uuid AND
 (CASE WHEN sqlc.arg(provider_session)::text<>'' THEN g.provider_session=sqlc.arg(provider_session)::text
  ELSE g.person_id=(SELECT i.person_id FROM sign_in_identities i JOIN sign_in_providers p ON p.issuer=i.issuer WHERE p.id=sqlc.arg(provider_id)::uuid AND i.subject=sqlc.arg(subject)::text) END);

-- name: AddOAuthToken :exec
INSERT INTO oauth_tokens(token_hash,grant_id,refresh,expires_at)
SELECT sqlc.arg(token_hash)::bytea,g.id,sqlc.arg(refresh)::boolean,CASE WHEN sqlc.arg(refresh)::boolean THEN g.expires_at ELSE least(g.expires_at,now()+interval '15 minutes') END
FROM oauth_grants g WHERE g.id=sqlc.arg(grant_id)::uuid;

-- name: RefreshToken :one
-- Two tabs, or an answer that got lost, may bring the same token twice in a short time.
SELECT t.grant_id,(CASE WHEN a.kind='address' THEN g.rights ELSE ARRAY(SELECT one FROM unnest(g.rights) one WHERE one=ANY(a.rights)) END)::text[] AS rights,(t.replaced_at IS NOT NULL AND t.replaced_at<now()-interval '30 seconds')::boolean AS copied
FROM oauth_tokens t JOIN oauth_grants g ON g.id=t.grant_id JOIN oauth_apps a ON a.id=g.app_id JOIN people p ON p.id=g.person_id AND p.active
WHERE t.token_hash=sqlc.arg(token_hash)::bytea AND t.refresh AND g.app_id=sqlc.arg(app_id)::text AND g.idle_until>now() AND g.expires_at>now()
FOR UPDATE OF t;

-- name: ReplaceRefreshToken :exec
WITH old AS (UPDATE oauth_tokens SET replaced_at=coalesce(replaced_at,now()) WHERE token_hash=sqlc.arg(token_hash)::bytea RETURNING grant_id)
UPDATE oauth_grants g SET idle_until=least(g.expires_at,now()+interval '4 days') FROM old WHERE g.id=old.grant_id;

-- name: EndGrant :exec
DELETE FROM oauth_grants WHERE id=sqlc.arg(id)::uuid;

-- name: EndGrantOfToken :exec
DELETE FROM oauth_grants g USING oauth_tokens t WHERE t.grant_id=g.id AND t.token_hash=sqlc.arg(token_hash)::bytea AND g.app_id=sqlc.arg(app_id)::text;

-- name: OAuthCode :one
SELECT c.person_id,c.rights,c.only_mcp,c.redirect,c.challenge,c.used,c.grant_id,(c.expires_at<=now())::boolean AS expired FROM oauth_codes c JOIN people p ON p.id=c.person_id AND p.active
WHERE c.code_hash=sqlc.arg(code_hash)::bytea AND c.app_id=sqlc.arg(app_id)::text FOR UPDATE OF c;

-- name: UseOAuthCode :exec
UPDATE oauth_codes SET used=true,grant_id=sqlc.narg(grant_id)::uuid WHERE code_hash=sqlc.arg(code_hash)::bytea;

-- name: CreateApp :exec
INSERT INTO oauth_apps(id,kind,name,redirects,rights,machine_id,ends_at,owner_id)
VALUES(sqlc.arg(id)::text,sqlc.arg(kind)::text,sqlc.arg(name)::text,sqlc.arg(redirects)::text[],sqlc.arg(rights)::text[],sqlc.narg(machine_id)::uuid,sqlc.narg(ends_at)::timestamptz,sqlc.narg(owner)::uuid);

-- name: ChangeApp :one
WITH a AS (UPDATE oauth_apps SET name=sqlc.arg(name)::text,redirects=sqlc.arg(redirects)::text[],rights=sqlc.arg(rights)::text[],ends_at=sqlc.narg(ends_at)::timestamptz
 WHERE id=sqlc.arg(id)::text AND kind=sqlc.arg(kind)::text AND kind IN ('registered','machine') RETURNING machine_id),
 p AS (UPDATE people SET name=sqlc.arg(name)::text FROM a WHERE people.id=a.machine_id)
SELECT machine_id FROM a;

-- name: AddAppSecret :exec
INSERT INTO oauth_secrets(hash,app_id) VALUES(sqlc.arg(hash)::bytea,sqlc.arg(app_id)::text);

-- name: EndAppSecrets :exec
-- The earlier secrets keep working for a while, so that a script can be changed without a break.
UPDATE oauth_secrets SET expires_at=least(expires_at,now()+sqlc.arg(hours)::int*interval '1 hour') WHERE app_id=sqlc.arg(app_id)::text;

-- name: EndAppGrants :exec
DELETE FROM oauth_grants WHERE app_id=sqlc.arg(app_id)::text;

-- name: RemoveApp :one
-- The account of a machine stays, so its name stays in the history of what it did.
WITH a AS (DELETE FROM oauth_apps WHERE id=sqlc.arg(id)::text AND kind=sqlc.arg(kind)::text AND kind<>'web' RETURNING name,machine_id),
 p AS (UPDATE people SET active=false,deleted_at=now() FROM a WHERE people.id=a.machine_id),
 m AS (DELETE FROM person_roles USING a WHERE person_id=a.machine_id)
SELECT name FROM a;

-- name: AddPendingLink :exec
-- A provider sign-in that found an existing account, waiting for that account to sign in. Old ones go on the way.
WITH old AS (DELETE FROM pending_sign_in_links WHERE expires_at<=now())
INSERT INTO pending_sign_in_links(token_hash,provider_id,person_id,issuer,subject,account)
VALUES(sqlc.arg(token_hash)::bytea,sqlc.arg(provider_id)::uuid,sqlc.arg(person_id)::uuid,sqlc.arg(issuer)::text,sqlc.arg(subject)::text,sqlc.arg(account)::text);

-- name: PendingLink :one
SELECT l.person_id,p.name,o.id AS provider_id,o.name AS provider,o.kind
FROM pending_sign_in_links l JOIN people p ON p.id=l.person_id AND p.active JOIN sign_in_providers o ON o.id=l.provider_id AND o.enabled
WHERE l.token_hash=sqlc.arg(token_hash)::bytea AND l.expires_at>now();

-- name: TakePendingLink :one
-- Each pending link is used once, whether it links or not.
DELETE FROM pending_sign_in_links WHERE token_hash=sqlc.arg(token_hash)::bytea
RETURNING person_id,provider_id,issuer,subject,account,(expires_at>now())::boolean AS live;

-- name: MyTimeZone :one
SELECT time_zone FROM people WHERE id=$1;

-- name: SetTimeZone :one
-- Only a name that Postgres knows, or empty for the server's time zone.
UPDATE people SET time_zone=sqlc.arg(time_zone)::text
WHERE id=sqlc.arg(id)::uuid AND (sqlc.arg(time_zone)::text='' OR known_time_zone(sqlc.arg(time_zone)::text))
RETURNING time_zone;

-- name: TimeZoneNames :many
SELECT time_zones()::text AS name;

-- name: InvitePerson :exec
WITH person AS (INSERT INTO people (email, name, password_hash) VALUES ($1, $2, $4) RETURNING id)
INSERT INTO person_roles(person_id,role) SELECT id,$3 FROM person;

-- name: PersonByLogin :one
-- A username has no @, so it never matches someone else's address.
SELECT * FROM people WHERE (email=sqlc.arg(login)::text OR username=sqlc.arg(login)::text) AND active;

-- name: ProviderIssuers :many
-- The providers that a server command can link an account to.
SELECT name,issuer FROM sign_in_providers WHERE enabled AND issuer<>'' ORDER BY name;

-- name: PersonByEmail :one
SELECT * FROM people WHERE email = $1 AND NOT machine;

-- name: AddSignInIdentity :exec
INSERT INTO sign_in_identities (issuer, subject, person_id, account) VALUES ($1, $2, $3, sqlc.arg(account)::text);

-- name: SyncPersonName :exec
UPDATE people SET name=sqlc.arg(name)::text WHERE id=sqlc.arg(id)::uuid AND name<>sqlc.arg(name)::text;

-- name: SetIdentityAccount :exec
-- The name can change at the provider, so it is kept up to date at each sign-in.
UPDATE sign_in_identities SET account=sqlc.arg(account)::text WHERE issuer=sqlc.arg(issuer)::text AND subject=sqlc.arg(subject)::text AND account<>sqlc.arg(account)::text;

-- name: SetSetupCode :exec
UPDATE instance_settings SET setup_code=sqlc.arg(code)::bytea,setup_open_until=NULL;

-- name: OpenSetup :exec
UPDATE instance_settings SET setup_code=NULL,setup_open_until=now()+make_interval(mins=>sqlc.arg(minutes)::int);

-- name: SetupState :one
-- Every account counts, deactivated and deleted ones too: a kam that lost its Root is not a new one.
SELECT setup_code,setup_open_until,coalesce(setup_open_until>now(),false)::boolean AS open,
 (NOT EXISTS(SELECT 1 FROM people WHERE kind NOT IN ('bot','system')))::boolean AS fresh
FROM instance_settings;

-- name: FinishSetup :exec
UPDATE instance_settings SET setup_code=NULL,setup_open_until=NULL,onboarding=CASE WHEN sqlc.arg(fresh)::boolean THEN 'team' ELSE onboarding END;

-- name: InstanceAbout :one
SELECT name,onboarding FROM instance_settings;

-- name: CreatePerson :one
INSERT INTO people(name,email,username) VALUES(sqlc.arg(name)::text,sqlc.arg(email)::text,nullif(sqlc.arg(username)::text,'')) RETURNING id;

-- name: SignOutOthers :exec
-- Every session and app of the person ends, except the web session they are using.
WITH c AS (DELETE FROM oauth_codes WHERE person_id=sqlc.arg(id)::uuid)
DELETE FROM oauth_grants WHERE person_id=sqlc.arg(id)::uuid AND id<>sqlc.arg(keep)::uuid;

-- name: WebSessions :many
SELECT g.id,coalesce(g.device,'')::text AS device,coalesce(o.name,'')::text AS provider,g.created_at,(g.idle_until-interval '4 days')::timestamptz AS used_at
FROM oauth_grants g LEFT JOIN sign_in_providers o ON o.id=g.provider_id
WHERE g.person_id=sqlc.arg(person_id)::uuid AND g.app_id='web' AND g.idle_until>now() AND g.expires_at>now() ORDER BY used_at DESC,g.id;

-- name: EndWebSession :execrows
DELETE FROM oauth_grants WHERE id=sqlc.arg(id)::uuid AND person_id=sqlc.arg(person_id)::uuid AND app_id='web';

-- name: EndOtherWebSessions :execrows
DELETE FROM oauth_grants WHERE person_id=sqlc.arg(person_id)::uuid AND app_id='web' AND id<>sqlc.arg(keep)::uuid;

-- name: SignOutPerson :execrows
-- Apps that the person approved end as well, and so do their calendar link and unused password links.
WITH c AS (DELETE FROM oauth_codes WHERE person_id=sqlc.arg(id)::uuid),
 l AS (DELETE FROM password_links WHERE person_id=sqlc.arg(id)::uuid),
 k AS (DELETE FROM calendar_links WHERE person_id=sqlc.arg(id)::uuid)
DELETE FROM oauth_grants WHERE person_id=sqlc.arg(id)::uuid;

-- name: MyProviders :many
SELECT o.id,o.name,o.kind,o.enabled,must_link(o.id,i.person_id) AS required,i.account FROM sign_in_identities i JOIN sign_in_providers o ON o.issuer=i.issuer WHERE i.person_id=sqlc.arg(person_id)::uuid ORDER BY lower(o.name);

-- name: ProvidersFor :many
SELECT o.id,o.name,o.kind,must_link(o.id,sqlc.arg(person_id)::uuid) AS required FROM sign_in_providers o WHERE o.enabled ORDER BY lower(o.name),o.id;

-- name: UnlinkProvider :one
-- The role stays, as one from kam.
WITH gone AS (DELETE FROM sign_in_identities i USING sign_in_providers o WHERE o.issuer=i.issuer AND o.id=sqlc.arg(provider_id)::uuid AND i.person_id=sqlc.arg(person_id)::uuid RETURNING i.person_id),
 kept AS (UPDATE person_roles m SET provider_id=NULL WHERE m.person_id=sqlc.arg(person_id)::uuid AND m.provider_id=sqlc.arg(provider_id)::uuid)
SELECT count(*)::int FROM gone;

-- name: OtherWaysIn :one
-- Whether someone can still sign in without this provider: a password while passwords are on, or another provider that is on.
SELECT (s.password_login AND p.password_hash IS NOT NULL OR EXISTS(SELECT 1 FROM sign_in_identities i JOIN sign_in_providers o ON o.issuer=i.issuer AND o.enabled AND o.id<>sqlc.arg(provider_id)::uuid WHERE i.person_id=p.id))::boolean
FROM people p, instance_settings s WHERE p.id=sqlc.arg(person_id)::uuid;

-- name: SignInProvider :one
SELECT * FROM sign_in_providers WHERE id=sqlc.arg(id)::uuid;

-- name: ProviderRequired :one
SELECT must_link(sqlc.arg(provider_id)::uuid,sqlc.arg(person_id)::uuid);

-- name: AllowPassword :exec
-- Without it, the password goes as well, and links to choose one stop working.
UPDATE people SET password_allowed=sqlc.arg(allowed)::boolean,password_hash=CASE WHEN sqlc.arg(allowed)::boolean THEN password_hash END WHERE id=sqlc.arg(id)::uuid;

-- name: PasswordAllowed :one
SELECT password_allowed FROM people WHERE id=sqlc.arg(id)::uuid;

-- name: EnabledProviders :many
SELECT id,name,kind FROM sign_in_providers WHERE enabled ORDER BY lower(name),id;

-- name: CreateProvider :one
INSERT INTO sign_in_providers(kind,name,issuer,client_id,sealed_secret,scopes,roles_path,enabled,create_people,sync_roles)
VALUES(sqlc.arg(kind)::text,sqlc.arg(name)::text,sqlc.arg(issuer)::text,sqlc.arg(client_id)::text,sqlc.narg(sealed_secret)::bytea,sqlc.arg(scopes)::text,sqlc.arg(roles_path)::text,sqlc.arg(enabled)::boolean,sqlc.arg(create_people)::boolean,sqlc.arg(sync_roles)::boolean) RETURNING id;

-- name: ChangeProvider :execrows
-- Without a new secret the stored one stays.
UPDATE sign_in_providers SET name=sqlc.arg(name)::text,issuer=sqlc.arg(issuer)::text,client_id=sqlc.arg(client_id)::text,sealed_secret=coalesce(sqlc.narg(sealed_secret)::bytea,sealed_secret),
 scopes=sqlc.arg(scopes)::text,roles_path=sqlc.arg(roles_path)::text,enabled=sqlc.arg(enabled)::boolean,create_people=sqlc.arg(create_people)::boolean,only_from=sqlc.arg(only_from)::text,sync_roles=sqlc.arg(sync_roles)::boolean,sync_name=sqlc.arg(sync_name)::boolean,sign_out_there=sqlc.arg(sign_out_there)::boolean,follow_session=sqlc.arg(follow_session)::boolean,required_roles=sqlc.arg(required_roles)::text[]
WHERE id=sqlc.arg(id)::uuid;

-- name: AddProviderRole :exec
INSERT INTO sign_in_roles(provider_id,value,role,position) VALUES(sqlc.arg(provider_id)::uuid,sqlc.arg(value)::text,sqlc.arg(role)::text,sqlc.arg(position)::int);

-- name: ProviderRoles :many
SELECT value,role FROM sign_in_roles WHERE provider_id=sqlc.arg(provider_id)::uuid ORDER BY position,value;

-- name: GiveProviderRole :exec
-- Whoever was made Root by hand stays Root.
INSERT INTO person_roles(person_id,role,provider_id) VALUES(sqlc.arg(person_id)::uuid,sqlc.arg(role)::text,sqlc.arg(provider_id)::uuid)
ON CONFLICT(person_id) DO UPDATE SET role=excluded.role,provider_id=excluded.provider_id WHERE person_roles.role<>'root';

-- name: DropProviderRole :exec
-- The provider does not give one any more.
DELETE FROM person_roles WHERE person_id=sqlc.arg(person_id)::uuid AND provider_id=sqlc.arg(provider_id)::uuid;

-- name: AccountRole :one
SELECT coalesce((SELECT role FROM person_roles WHERE person_id=sqlc.arg(person_id)::uuid),'')::text;

-- name: PersonByIdentity :one
SELECT p.id,p.active FROM people p JOIN sign_in_identities i ON i.person_id=p.id WHERE i.issuer=sqlc.arg(issuer)::text AND i.subject=sqlc.arg(subject)::text;

-- name: CountAttempt :one
-- Counts before the password is checked, so many attempts at once do not get past the limit.
INSERT INTO sign_in_attempts(key,count,until) VALUES(sqlc.arg(key)::text,1,now()+interval '15 minutes')
ON CONFLICT(key) DO UPDATE SET count=CASE WHEN sign_in_attempts.until<now() THEN 1 ELSE sign_in_attempts.count+1 END,
 until=CASE WHEN sign_in_attempts.until<now() THEN now()+interval '15 minutes' ELSE sign_in_attempts.until END
RETURNING count;

-- name: DeleteSignInAttempts :exec
DELETE FROM sign_in_attempts WHERE key=ANY(sqlc.arg(keys)::text[]);

-- name: AddPasswordLink :exec
INSERT INTO password_links(token_hash,person_id,expires_at) VALUES(sqlc.arg(token_hash)::bytea,sqlc.arg(person_id)::uuid,now()+sqlc.arg(minutes)::int*interval '1 minute');

-- name: DropPasswordLinks :exec
DELETE FROM password_links WHERE person_id=sqlc.arg(person_id)::uuid;

-- name: PasswordLink :one
SELECT p.id,p.name,l.by_email,p.email,(p.password_hash IS NOT NULL)::boolean AS had_password FROM password_links l JOIN people p ON p.id=l.person_id WHERE l.token_hash=sqlc.arg(token_hash)::bytea AND l.expires_at>now() AND p.active AND p.password_allowed;

-- name: UsePasswordLink :one
DELETE FROM password_links l WHERE l.token_hash=sqlc.arg(token_hash)::bytea AND l.expires_at>now() RETURNING l.person_id;

-- name: SetPersonPassword :exec
UPDATE people SET password_hash=sqlc.arg(password_hash)::text WHERE id=sqlc.arg(id)::uuid;

-- name: DiscardSignInLeftovers :exec
WITH a AS (DELETE FROM sign_in_attempts WHERE until<now()),
 l AS (DELETE FROM password_links WHERE expires_at<now()),
 t AS (DELETE FROM sign_in_steps WHERE expires_at<now()),
 h AS (DELETE FROM two_step_challenges WHERE expires_at<now()),
 c AS (DELETE FROM oauth_codes WHERE expires_at<now()-interval '1 hour'),
 o AS (DELETE FROM oauth_tokens WHERE expires_at<now()),
 x AS (DELETE FROM oauth_secrets WHERE expires_at<now())
DELETE FROM oauth_grants WHERE expires_at<now() OR idle_until<now();

-- name: PasswordsAllowed :one
SELECT password_login FROM instance_settings;

-- name: AllowPasswords :exec
UPDATE instance_settings SET password_login=true;

-- name: SetRole :execrows
-- A change by hand counts as from kam. A provider that syncs roles sets its own again at the next sign-in.
INSERT INTO person_roles(person_id,role) VALUES(sqlc.arg(person_id)::uuid,sqlc.arg(role)::text)
ON CONFLICT(person_id) DO UPDATE SET role=excluded.role,provider_id=NULL;
