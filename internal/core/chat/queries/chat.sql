-- name: CountPilot :exec
INSERT INTO pilot_counts(topic,name) SELECT unnest(sqlc.arg(topics)::text[]),unnest(sqlc.arg(names)::text[])
ON CONFLICT(day,topic,name) DO UPDATE SET count=pilot_counts.count+1;

-- name: ChatAsker :one
SELECT p.id,p.email,p.name,m.role,coalesce((SELECT array_agg(r.permission) FROM role_permissions r WHERE r.kind=m.role_kind AND r.role=m.role),'{}')::text[] AS permissions
FROM people p JOIN members m ON m.person_id=p.id
WHERE p.id=sqlc.arg(person_id)::uuid AND p.active;
