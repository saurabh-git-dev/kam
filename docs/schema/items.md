# Items

Work items, their activity, people, values and links.

Made from the migrations of `internal/core/migrations/*_items_*.sql`. Written by
`KAM_UPDATE_SCHEMA_DOCS=1 bash scripts/test-db.sh -run TestMigrations ./internal/integration`.

```mermaid
erDiagram
    code_host_objects }o--|| item_activities : "code_object_id"
    cycles }o--|| work_items : "project_id, cycle_id"
    item_attachments }o--|| item_text_version_files : "file_id"
    item_comments }o--|| comment_reactions : "comment_id"
    item_comments }o--|| item_activities : "comment_id"
    item_comments }o--|| item_attachments : "comment_id"
    item_comments }o--|| item_text_versions : "comment_id"
    item_text_versions }o--|| item_text_version_files : "version_id"
    labels }o--|| item_labels : "project_id, label_id"
    modules }o--|| work_items : "project_id, module_id"
    people }o--|| comment_reactions : "person_id"
    people }o--|| file_drafts : "uploaded_by"
    people }o--|| item_activities : "actor"
    people }o--|| item_activities : "on_behalf_of"
    people }o--|| item_assignees : "person_id"
    people }o--|| item_attachments : "deleted_by"
    people }o--|| item_attachments : "uploaded_by"
    people }o--|| item_comments : "author"
    people }o--|| item_comments : "deleted_by"
    people }o--|| item_comments : "on_behalf_of"
    people }o--|| item_links : "added_by"
    people }o--|| item_merge_rules : "set_by"
    people }o--|| item_reminders : "person_id"
    people }o--|| item_text_versions : "edited_by"
    people }o--|| item_watchers : "person_id"
    people }o--|| saved_view_choices : "person_id"
    people }o--|| saved_views : "owner_id"
    people }o--|| work_items : "created_by"
    project_fields }o--|| item_field_values : "project_id, field_id"
    project_states }o--|| work_items : "project_id, state_id"
    projects }o--|| item_former_keys : "project_id"
    projects }o--|| item_relations : "project_id"
    projects }o--|| item_relations : "target_project_id"
    projects }o--|| item_templates : "project_id"
    projects }o--|| saved_view_choices : "project_id"
    projects }o--|| saved_views : "project_id"
    projects }o--|| work_items : "project_id"
    saved_views }o--|| saved_view_choices : "view_id"
    work_items }o--|| item_activities : "item_id"
    work_items }o--|| item_assignees : "item_id"
    work_items }o--|| item_attachments : "item_id"
    work_items }o--|| item_comments : "item_id"
    work_items }o--|| item_field_values : "project_id, item_id"
    work_items }o--|| item_former_keys : "item_id"
    work_items }o--|| item_labels : "project_id, item_id"
    work_items }o--|| item_links : "item_id"
    work_items }o--|| item_merge_rules : "item_id"
    work_items }o--|| item_relations : "project_id, source_id"
    work_items }o--|| item_relations : "target_project_id, target_id"
    work_items }o--|| item_reminders : "item_id"
    work_items }o--|| item_text_versions : "item_id"
    work_items }o--|| item_watchers : "item_id"
```

## comment_reactions

| Column | Type | Null | Default |
|---|---|---|---|
| comment_id | bigint |  |  |
| person_id | uuid |  |  |
| emoji | text |  |  |
| via | text |  | ''::text |
| at | timestamp with time zone |  | now() |

- FOREIGN KEY (comment_id) REFERENCES item_comments(id) ON DELETE CASCADE
- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
- PRIMARY KEY (comment_id, person_id, emoji)

## discarded_files

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  |  |
| due_at | timestamp with time zone |  | now() |

- PRIMARY KEY (id)

## file_drafts

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  |  |
| uploaded_by | uuid |  |  |
| file_name | text |  |  |
| size_bytes | bigint |  |  |
| media_type | text |  | ''::text |
| sha256 | text |  | ''::text |
| modified_ms | bigint | yes |  |
| created_at | timestamp with time zone |  | now() |

- CHECK (((length(file_name) >= 1) AND (length(file_name) <= 200)))
- CHECK ((size_bytes >= 0))
- FOREIGN KEY (uploaded_by) REFERENCES people(id)
- PRIMARY KEY (id)
- CREATE INDEX file_drafts_created ON file_drafts (created_at)

## item_activities

| Column | Type | Null | Default |
|---|---|---|---|
| id | bigint |  | identity |
| item_id | uuid |  |  |
| actor | uuid |  |  |
| field | text |  |  |
| old_value | text | yes |  |
| new_value | text |  |  |
| at | timestamp with time zone |  | now() |
| via | text |  | COALESCE(current_setting('app.via'::text, true), ''::text) |
| mentions | uuid[] |  | '{}'::uuid[] |
| on_behalf_of | uuid | yes |  |
| comment_id | bigint | yes |  |
| code_object_id | bigint | yes |  |

- CHECK (((field <> 'comment'::text) OR (comment_id IS NOT NULL)))
- CHECK (((via = ANY (ARRAY[''::text, 'slack'::text, 'pilot'::text, 'merge'::text, 'import'::text, 'mention'::text, 'restore'::text])) OR (via ~~ 'app:_%'::text)))
- FOREIGN KEY (actor) REFERENCES people(id)
- FOREIGN KEY (code_object_id) REFERENCES code_host_objects(id) ON DELETE SET NULL
- FOREIGN KEY (comment_id) REFERENCES item_comments(id) ON DELETE CASCADE
- FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE
- FOREIGN KEY (on_behalf_of) REFERENCES people(id) ON DELETE SET NULL
- PRIMARY KEY (id)
- CREATE INDEX item_activities_at ON item_activities (at)
- CREATE INDEX item_activities_code_object ON item_activities (code_object_id) WHERE (code_object_id IS NOT NULL)
- CREATE INDEX item_activities_comment ON item_activities (comment_id) WHERE (comment_id IS NOT NULL)
- CREATE INDEX item_activities_comments ON item_activities (item_id) WHERE (field = 'comment'::text)
- CREATE INDEX item_activities_latest ON item_activities (item_id, at DESC, id DESC)

## item_assignees

| Column | Type | Null | Default |
|---|---|---|---|
| item_id | uuid |  |  |
| person_id | uuid |  |  |

- FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE
- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
- PRIMARY KEY (item_id, person_id)
- CREATE INDEX item_assignees_person ON item_assignees (person_id)

## item_attachments

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  |  |
| item_id | uuid |  |  |
| file_name | text |  |  |
| size_bytes | bigint |  |  |
| uploaded_by | uuid |  |  |
| created_at | timestamp with time zone |  | now() |
| media_type | text |  | ''::text |
| sha256 | text |  | ''::text |
| modified_ms | bigint | yes |  |
| comment_id | bigint | yes |  |
| draft | boolean |  | false |
| deleted_at | timestamp with time zone | yes |  |
| deleted_by | uuid | yes |  |

- CHECK (((length(file_name) >= 1) AND (length(file_name) <= 200)))
- CHECK ((size_bytes >= 0))
- FOREIGN KEY (comment_id) REFERENCES item_comments(id) ON DELETE SET NULL
- FOREIGN KEY (deleted_by) REFERENCES people(id) ON DELETE SET NULL
- FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE
- FOREIGN KEY (uploaded_by) REFERENCES people(id)
- PRIMARY KEY (id)
- CREATE INDEX item_attachments_comment ON item_attachments (comment_id) WHERE (comment_id IS NOT NULL)
- CREATE INDEX item_attachments_draft ON item_attachments (created_at) WHERE draft
- CREATE INDEX item_attachments_item ON item_attachments (item_id)

## item_comments

| Column | Type | Null | Default |
|---|---|---|---|
| id | bigint |  |  |
| item_id | uuid |  |  |
| author | uuid |  |  |
| body | text |  |  |
| reply_to | bigint | yes |  |
| answers | bigint | yes |  |
| via | text |  | ''::text |
| mentions | uuid[] |  | '{}'::uuid[] |
| on_behalf_of | uuid | yes |  |
| created_at | timestamp with time zone |  | now() |
| edited_at | timestamp with time zone | yes |  |
| deleted_at | timestamp with time zone | yes |  |
| deleted_by | uuid | yes |  |

- CHECK (((answers IS NULL) OR (reply_to IS NOT NULL)))
- FOREIGN KEY (answers) REFERENCES item_comments(id) ON DELETE SET NULL
- FOREIGN KEY (author) REFERENCES people(id)
- FOREIGN KEY (deleted_by) REFERENCES people(id) ON DELETE SET NULL
- FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE
- FOREIGN KEY (on_behalf_of) REFERENCES people(id) ON DELETE SET NULL
- FOREIGN KEY (reply_to) REFERENCES item_comments(id) ON DELETE CASCADE
- PRIMARY KEY (id)
- CREATE INDEX item_comments_item ON item_comments (item_id) WHERE (deleted_at IS NULL)
- CREATE INDEX item_comments_replies ON item_comments (reply_to) WHERE (reply_to IS NOT NULL)
- CREATE INDEX item_comments_words ON item_comments USING gin (to_tsvector('english'::regconfig, body)) WHERE (deleted_at IS NULL)

## item_field_values

| Column | Type | Null | Default |
|---|---|---|---|
| project_id | uuid |  |  |
| item_id | uuid |  |  |
| field_id | uuid |  |  |
| value | text[] |  |  |

- CHECK ((cardinality(value) > 0))
- FOREIGN KEY (project_id, field_id) REFERENCES project_fields(project_id, id) ON DELETE CASCADE
- FOREIGN KEY (project_id, item_id) REFERENCES work_items(project_id, id) ON DELETE CASCADE
- PRIMARY KEY (item_id, field_id)
- CREATE INDEX item_field_values_field ON item_field_values (project_id, field_id)

## item_former_keys

| Column | Type | Null | Default |
|---|---|---|---|
| project_id | uuid |  |  |
| number | bigint |  |  |
| item_id | uuid |  |  |
| moved_at | timestamp with time zone |  | now() |

- FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE
- FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
- PRIMARY KEY (project_id, number)
- CREATE INDEX item_former_keys_item ON item_former_keys (item_id)

## item_labels

| Column | Type | Null | Default |
|---|---|---|---|
| project_id | uuid |  |  |
| item_id | uuid |  |  |
| label_id | uuid |  |  |

- FOREIGN KEY (project_id, item_id) REFERENCES work_items(project_id, id) ON DELETE CASCADE
- FOREIGN KEY (project_id, label_id) REFERENCES labels(project_id, id) ON DELETE CASCADE
- PRIMARY KEY (item_id, label_id)
- CREATE INDEX item_labels_label ON item_labels (label_id)

## item_links

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  | gen_random_uuid() |
| item_id | uuid |  |  |
| title | text | yes |  |
| url | text |  |  |
| added_by | uuid |  |  |
| created_at | timestamp with time zone |  | now() |

- CHECK (((length(title) >= 1) AND (length(title) <= 200)))
- CHECK (((octet_length(url) >= 1) AND (octet_length(url) <= 2048)))
- FOREIGN KEY (added_by) REFERENCES people(id)
- FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE
- PRIMARY KEY (id)
- UNIQUE (item_id, url)

## item_merge_rules

| Column | Type | Null | Default |
|---|---|---|---|
| item_id | uuid |  |  |
| set_by | uuid |  |  |

- FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE
- FOREIGN KEY (set_by) REFERENCES people(id) ON DELETE CASCADE
- PRIMARY KEY (item_id)
- CREATE INDEX item_merge_rules_set_by ON item_merge_rules (set_by)

## item_relations

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  | gen_random_uuid() |
| project_id | uuid |  |  |
| source_id | uuid |  |  |
| target_id | uuid |  |  |
| kind | text |  |  |
| duplicate_item_id | uuid | yes |  |
| target_project_id | uuid |  |  |

- CHECK (((duplicate_item_id IS NULL) OR ((kind = 'duplicate'::text) AND ((duplicate_item_id = source_id) OR (duplicate_item_id = target_id)))))
- CHECK (((kind <> ALL (ARRAY['related'::text, 'duplicate'::text])) OR (source_id < target_id)))
- CHECK ((kind = ANY (ARRAY['blocks'::text, 'implements'::text, 'related'::text, 'duplicate'::text, 'parent'::text])))
- CHECK ((source_id <> target_id))
- FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
- FOREIGN KEY (project_id, source_id) REFERENCES work_items(project_id, id) ON DELETE CASCADE
- FOREIGN KEY (target_project_id) REFERENCES projects(id) ON DELETE CASCADE
- FOREIGN KEY (target_project_id, target_id) REFERENCES work_items(project_id, id) ON DELETE CASCADE
- PRIMARY KEY (id)
- UNIQUE (source_id, target_id, kind)
- CREATE INDEX item_relations_target ON item_relations (target_id)
- CREATE UNIQUE INDEX work_item_single_parent ON item_relations (source_id) WHERE (kind = 'parent'::text)

## item_reminders

| Column | Type | Null | Default |
|---|---|---|---|
| item_id | uuid |  |  |
| kind | text |  |  |
| due_on | date |  |  |
| sent_at | timestamp with time zone |  | now() |
| person_id | uuid |  |  |

- CHECK ((kind = ANY (ARRAY['due soon'::text, 'overdue'::text])))
- FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE
- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
- PRIMARY KEY (item_id, person_id, kind, due_on)

## item_templates

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  | gen_random_uuid() |
| project_id | uuid |  |  |
| name | text |  |  |
| title | text |  | ''::text |
| priority | text |  |  |
| description | text |  | ''::text |
| label_ids | uuid[] |  | '{}'::uuid[] |

- CHECK (((length(name) >= 1) AND (length(name) <= 120)))
- CHECK ((length(title) <= 250))
- CHECK ((priority = ANY (ARRAY['urgent'::text, 'high'::text, 'medium'::text, 'low'::text, 'none'::text])))
- FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
- PRIMARY KEY (id)
- UNIQUE (project_id, name)

## item_text_version_files

| Column | Type | Null | Default |
|---|---|---|---|
| version_id | bigint |  |  |
| file_id | uuid |  |  |
| placement | text |  |  |

- FOREIGN KEY (file_id) REFERENCES item_attachments(id)
- FOREIGN KEY (version_id) REFERENCES item_text_versions(id) ON DELETE CASCADE
- PRIMARY KEY (version_id, file_id)
- CREATE INDEX item_text_version_files_file ON item_text_version_files (file_id)

## item_text_versions

| Column | Type | Null | Default |
|---|---|---|---|
| id | bigint |  | identity |
| item_id | uuid |  |  |
| comment_id | bigint | yes |  |
| version | integer |  |  |
| body | text |  |  |
| edited_by | uuid |  |  |
| edited_at | timestamp with time zone |  | now() |

- CHECK ((version >= 1))
- FOREIGN KEY (comment_id) REFERENCES item_comments(id) ON DELETE CASCADE
- FOREIGN KEY (edited_by) REFERENCES people(id)
- FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE
- PRIMARY KEY (id)
- CREATE INDEX item_text_versions_comment ON item_text_versions (comment_id) WHERE (comment_id IS NOT NULL)
- CREATE UNIQUE INDEX item_text_versions_text ON item_text_versions (item_id, comment_id, version) NULLS NOT DISTINCT

## item_watchers

| Column | Type | Null | Default |
|---|---|---|---|
| item_id | uuid |  |  |
| person_id | uuid |  |  |
| watching | boolean |  |  |

- FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE
- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
- PRIMARY KEY (item_id, person_id)

## missing_files

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  |  |
| found_at | timestamp with time zone |  | now() |

- PRIMARY KEY (id)

## saved_view_choices

| Column | Type | Null | Default |
|---|---|---|---|
| project_id | uuid |  |  |
| person_id | uuid |  |  |
| view_id | uuid |  |  |

- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
- FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
- FOREIGN KEY (view_id) REFERENCES saved_views(id) ON DELETE CASCADE
- PRIMARY KEY (project_id, person_id)

## saved_views

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  | gen_random_uuid() |
| project_id | uuid |  |  |
| owner_id | uuid | yes |  |
| name | text |  |  |
| layout | text |  |  |
| search | text |  |  |
| priority | text |  |  |
| only_mine | boolean |  |  |
| display | jsonb |  | '{}'::jsonb |
| icon | text |  | 'layers'::text |
| position | integer |  | 0 |
| visibility | text |  | 'private'::text |
| project_default | boolean |  | false |
| updated_at | timestamp with time zone |  | now() |
| slug | text |  |  |

- CHECK ((layout = ANY (ARRAY['board'::text, 'list'::text, 'table'::text, 'calendar'::text, 'timeline'::text])))
- CHECK (((NOT project_default) OR (owner_id IS NULL)))
- CHECK ((project_default OR (owner_id IS NOT NULL)))
- FOREIGN KEY (owner_id) REFERENCES people(id)
- FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
- PRIMARY KEY (id)
- UNIQUE (project_id, owner_id, name)
- CREATE UNIQUE INDEX saved_views_project_default ON saved_views (project_id) WHERE project_default
- CREATE UNIQUE INDEX saved_views_slug ON saved_views (project_id, slug)

## work_items

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  | gen_random_uuid() |
| project_id | uuid |  |  |
| number | bigint |  |  |
| title | text |  |  |
| state_id | uuid |  |  |
| created_by | uuid |  |  |
| completed_at | timestamp with time zone | yes |  |
| module_id | uuid | yes |  |
| cycle_id | uuid | yes |  |
| description | text |  | ''::text |
| priority | text |  | 'none'::text |
| snoozed_until | timestamp with time zone | yes |  |
| start_date | date | yes |  |
| due_date | date | yes |  |
| created_at | timestamp with time zone |  | now() |
| updated_at | timestamp with time zone |  | now() |
| archived_at | timestamp with time zone | yes |  |
| rank | numeric |  |  |
| blocked | boolean |  | false |
| closed_at | timestamp with time zone | yes |  |

- CHECK (((length(title) >= 1) AND (length(title) <= 250)))
- CHECK ((priority = ANY (ARRAY['urgent'::text, 'high'::text, 'medium'::text, 'low'::text, 'none'::text])))
- CHECK ((start_date <= due_date))
- FOREIGN KEY (created_by) REFERENCES people(id)
- FOREIGN KEY (project_id, cycle_id) REFERENCES cycles(project_id, id)
- FOREIGN KEY (project_id, module_id) REFERENCES modules(project_id, id)
- FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
- FOREIGN KEY (project_id, state_id) REFERENCES project_states(project_id, id)
- PRIMARY KEY (id)
- UNIQUE (project_id, id)
- UNIQUE (project_id, number)
- CREATE INDEX work_items_board ON work_items (project_id, closed_at, state_id) WHERE (archived_at IS NULL)
- CREATE INDEX work_items_closed_page ON work_items (state_id, closed_at DESC, number DESC) WHERE ((archived_at IS NULL) AND (closed_at IS NOT NULL))
- CREATE INDEX work_items_rank ON work_items (project_id, rank)
- CREATE INDEX work_items_words ON work_items USING gin (to_tsvector('english'::regconfig, ((title \|\| ' '::text) \|\| description)))
