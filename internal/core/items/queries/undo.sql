-- name: LockWritableItem :one
-- Locks an item that the actor may change, so that an undo checks and reverts what nobody else changes meanwhile.
SELECT w.id FROM work_items w JOIN projects p ON p.id=w.project_id
WHERE p.key=sqlc.arg(key)::text AND w.id=sqlc.arg(item_id)::uuid AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)
FOR UPDATE OF w;

-- name: ActivityToUndo :many
-- Entries of an item's log by their ids, whoever made them, with what an undo checks: whether a comment is still there,
-- whether the item still has what each set, and whether the item changed after it. The labels name a status or a
-- person as people read them.
SELECT h.id,h.actor_id,h.field,coalesce(h.old_value,'')::text AS old_value,coalesce(h.new_value,'')::text AS new_value,
 coalesce(old_state.name,old_person.name,h.old_value,'')::text AS old_label,coalesce(new_state.name,new_person.name,h.new_value,'')::text AS new_label,
 (h.field<>'comment' OR EXISTS(SELECT 1 FROM item_comments c WHERE c.id=h.comment_id AND c.deleted_at IS NULL))::boolean AS present,
 (CASE h.field
  WHEN 'state' THEN h.new_value=w.state_id::text
  WHEN 'priority' THEN h.new_value=w.priority
  WHEN 'due date' THEN coalesce(h.new_value,'')=coalesce(w.due_date::text,'')
  WHEN 'label' THEN EXISTS(SELECT 1 FROM item_labels il JOIN labels l ON l.id=il.label_id
   WHERE il.item_id=w.id AND l.name=coalesce(nullif(h.new_value,''),h.old_value))=(coalesce(h.new_value,'')<>'')
  WHEN 'assignee' THEN (coalesce(h.new_value,'')='' OR EXISTS(SELECT 1 FROM item_assignees a WHERE a.item_id=w.id AND a.person_id::text=h.new_value))
   AND (coalesce(h.old_value,'') IN ('',coalesce(h.new_value,'')) OR NOT EXISTS(SELECT 1 FROM item_assignees a WHERE a.item_id=w.id AND a.person_id::text=h.old_value))
  ELSE true END)::boolean AS is_current,
 h.created_at AS at,EXISTS(SELECT 1 FROM item_activities later WHERE later.item_id=w.id AND later.id>h.id AND later.created_at<>h.created_at
  AND later.field NOT IN ('comment','reaction','reminder','merge','code','blocked'))::boolean AS changed_since
FROM item_activities h JOIN work_items w ON w.id=h.item_id JOIN projects p ON p.id=w.project_id
LEFT JOIN project_states old_state ON h.field='state' AND old_state.project_id=p.id AND old_state.id::text=h.old_value
LEFT JOIN project_states new_state ON h.field='state' AND new_state.project_id=p.id AND new_state.id::text=h.new_value
LEFT JOIN people old_person ON h.field='assignee' AND old_person.id::text=h.old_value
LEFT JOIN people new_person ON h.field='assignee' AND new_person.id::text=h.new_value
WHERE p.key=sqlc.arg(key)::text AND w.id=sqlc.arg(item_id)::uuid AND h.id=ANY(sqlc.arg(ids)::bigint[])
ORDER BY h.id;

-- name: ProjectLabelNamed :one
SELECT l.id FROM labels l JOIN projects p ON p.id=l.project_id WHERE p.key=sqlc.arg(key)::text AND l.name=sqlc.arg(name)::text;

-- name: RevertingActivity :many
-- What the actor just recorded on the item in this transaction, apart from the entries that it undoes.
SELECT id FROM item_activities
WHERE item_id=sqlc.arg(item_id)::uuid AND actor_id=sqlc.arg(actor)::uuid AND created_at=now() AND NOT id=ANY(sqlc.arg(undone)::bigint[])
ORDER BY id;
