-- description: Whether a file was added to an item by itself: not with a comment, and not shown in the description's
-- or a comment's text. The item's attachment list and the board's count show only those.
-- migrate: up
CREATE FUNCTION standalone_file(file_id uuid, item uuid, comment bigint) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT comment IS NULL
  AND NOT EXISTS(SELECT 1 FROM work_items w WHERE w.id=item AND file_id=ANY(text_files(w.description)))
  AND NOT EXISTS(SELECT 1 FROM item_comments c WHERE c.item_id=item AND file_id=ANY(text_files(c.body)))
$$;

-- migrate: down
DROP FUNCTION standalone_file(uuid, uuid, bigint);
