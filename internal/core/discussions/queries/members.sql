-- Who may read a channel: the members its provider reports, and the people of kam added in kam.

-- name: GetProviderChannel :one
-- The channel a provider names, in the workspace it is connected to now.
SELECT c.id FROM discussion_channels c
WHERE c.source=sqlc.arg(provider)::text AND c.key=sqlc.arg(channel)::text AND c.archived_at IS NULL
ORDER BY c.created_at LIMIT 1;

-- name: AddProviderMembers :exec
INSERT INTO discussion_members(channel_id,discussion_person_id)
SELECT sqlc.arg(channel_id)::uuid,d.id
FROM (SELECT unnest(sqlc.arg(workspaces)::text[]) AS workspace,unnest(sqlc.arg(keys)::text[]) AS key) x
JOIN discussion_people d ON d.source=sqlc.arg(provider)::text AND d.workspace=x.workspace AND d.key=x.key
ON CONFLICT DO NOTHING;

-- name: RemoveProviderMember :exec
-- Only the membership goes: the account and its link to a person of kam stay, so its messages keep their author.
DELETE FROM discussion_members m USING discussion_people d
WHERE m.channel_id=sqlc.arg(channel_id)::uuid AND d.id=m.discussion_person_id
 AND d.source=sqlc.arg(provider)::text AND d.workspace=sqlc.arg(workspace)::text AND d.key=sqlc.arg(key)::text;

-- name: RemoveAbsentProviderMembers :exec
-- The provider members that its full list no longer has. People added in kam stay.
DELETE FROM discussion_members m
WHERE m.channel_id=sqlc.arg(channel_id)::uuid AND m.discussion_person_id IS NOT NULL
 AND NOT EXISTS(SELECT 1 FROM discussion_people d
  JOIN (SELECT unnest(sqlc.arg(workspaces)::text[]) AS workspace,unnest(sqlc.arg(keys)::text[]) AS key) x ON x.workspace=d.workspace AND x.key=d.key
  WHERE d.id=m.discussion_person_id AND d.source=sqlc.arg(provider)::text);

-- name: SetMembersConfirmed :exec
UPDATE discussion_channels SET members_synced_at=now() WHERE id=sqlc.arg(channel_id)::uuid;

-- name: ListChannelMembers :many
-- The memberships of a channel, for its members and for who manages discussions. Someone who is a member at the
-- provider and was also added in kam has two rows.
SELECT m.id,m.added_at,(m.person_id IS NOT NULL)::boolean AS added_here,coalesce(adder.name,'')::text AS added_by,
 coalesce(m.person_id,d.person_id) AS person_id,coalesce(u.name,d.person_name,d.name,'')::text AS name,coalesce(d.kind,'person')::text AS kind
FROM discussion_members m JOIN discussion_channels c ON c.id=m.channel_id
LEFT JOIN discussion_people d ON d.id=m.discussion_person_id
LEFT JOIN people u ON u.id=coalesce(m.person_id,d.person_id)
LEFT JOIN people adder ON adder.id=m.added_by
WHERE c.id=sqlc.arg(channel_id)::uuid AND (can(sqlc.arg(actor)::uuid,'discussions.manage')
 OR EXISTS(SELECT 1 FROM discussion_members dm JOIN people me ON me.id=sqlc.arg(actor)::uuid AND me.active
  LEFT JOIN discussion_people dp ON dp.id=dm.discussion_person_id
  WHERE dm.channel_id=c.id AND (dm.person_id=me.id OR dp.person_id=me.id
   AND (c.archived_at IS NOT NULL OR NOT c.source=ANY(sqlc.arg(connected)::text[]) OR c.members_synced_at>now()-interval '24 hours'))))
ORDER BY lower(coalesce(u.name,d.person_name,d.name,'')),m.id LIMIT 2000;

-- name: AddChannelMember :execrows
-- A person of kam is added by someone who manages discussions. Being a member at the provider too is no obstacle.
INSERT INTO discussion_members(channel_id,person_id,added_by)
SELECT c.id,u.id,sqlc.arg(actor)::uuid FROM discussion_channels c JOIN people u ON u.id=sqlc.arg(person_id)::uuid AND u.active
WHERE c.id=sqlc.arg(channel_id)::uuid AND can(sqlc.arg(actor)::uuid,'discussions.manage')
ON CONFLICT(channel_id,person_id) WHERE person_id IS NOT NULL DO UPDATE SET added_by=discussion_members.added_by;

-- name: RemoveChannelMember :execrows
-- Only someone added in kam is removed in kam.
DELETE FROM discussion_members m
WHERE m.id=sqlc.arg(member_id)::bigint AND m.channel_id=sqlc.arg(channel_id)::uuid AND m.person_id IS NOT NULL
 AND can(sqlc.arg(actor)::uuid,'discussions.manage');

-- name: ListReadableChannels :many
-- Which of the channels the person reads as a member: the one rule for it. Their own row in the channel counts always;
-- a provider account of theirs counts only while the provider's member list is fresh, when the provider is connected
-- and the channel is not archived.
SELECT c.id FROM discussion_channels c JOIN people me ON me.id=sqlc.arg(actor)::uuid AND me.active
WHERE c.id=ANY(sqlc.arg(channel_ids)::uuid[]) AND EXISTS(
 SELECT 1 FROM discussion_members dm LEFT JOIN discussion_people dp ON dp.id=dm.discussion_person_id
 WHERE dm.channel_id=c.id AND (dm.person_id=me.id OR dp.person_id=me.id
  AND (c.archived_at IS NOT NULL OR NOT c.source=ANY(sqlc.arg(connected)::text[]) OR c.members_synced_at>now()-interval '24 hours')));
