-- description: A file is standalone by where it came from: added to the item by itself, and never shown in the
-- description's or a comment's text, in any version. A file once inline stays out of the attachment list after the
-- text drops it, since older versions show it and bringing one back needs it.
-- migrate: up
CREATE OR REPLACE FUNCTION standalone_file(file_id uuid, item uuid, comment bigint) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT comment IS NULL
  AND NOT EXISTS(SELECT 1 FROM item_text_version_files f WHERE f.file_id=standalone_file.file_id AND f.placement='inline')
  AND NOT EXISTS(SELECT 1 FROM work_items w WHERE w.id=item AND file_id=ANY(text_files(w.description)))
  AND NOT EXISTS(SELECT 1 FROM item_comments c WHERE c.item_id=item AND file_id=ANY(text_files(c.body)))
$$;

-- migrate: down
CREATE OR REPLACE FUNCTION standalone_file(file_id uuid, item uuid, comment bigint) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT comment IS NULL
  AND NOT EXISTS(SELECT 1 FROM work_items w WHERE w.id=item AND file_id=ANY(text_files(w.description)))
  AND NOT EXISTS(SELECT 1 FROM item_comments c WHERE c.item_id=item AND file_id=ANY(text_files(c.body)))
$$;
