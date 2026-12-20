# Wiki

Wiki pages, their versions, drafts and files.

Made from the migrations of `internal/core/migrations/*_wiki_*.sql`. Written by
`KAM_UPDATE_SCHEMA_DOCS=1 bash scripts/test-db.sh -run TestMigrations ./internal/integration`.

```mermaid
erDiagram
    people }o--|| wiki_draft_people : "person"
    people }o--|| wiki_draft_steps : "author"
    people }o--|| wiki_files : "uploaded_by"
    people }o--|| wiki_pages : "created_by"
    people }o--|| wiki_pages : "deleted_by"
    people }o--|| wiki_pages : "private_to"
    people }o--|| wiki_pages : "updated_by"
    people }o--|| wiki_versions : "edited_by"
    people }o--|| wiki_versions : "private_to"
    wiki_drafts }o--|| wiki_draft_people : "draft"
    wiki_drafts }o--|| wiki_draft_steps : "draft"
    wiki_pages }o--|| wiki_drafts : "page_id"
    wiki_pages }o--|| wiki_files : "page_id"
    wiki_pages }o--|| wiki_versions : "page_id"
```

## wiki_draft_people

| Column | Type | Null | Default |
|---|---|---|---|
| draft | uuid |  |  |
| client | bigint |  |  |
| person | uuid |  |  |
| place | text |  | ''::text |
| seen_at | timestamp with time zone |  | now() |

- CHECK ((length(place) <= 2000))
- FOREIGN KEY (draft) REFERENCES wiki_drafts(id) ON DELETE CASCADE
- FOREIGN KEY (person) REFERENCES people(id)
- PRIMARY KEY (draft, client)

## wiki_draft_steps

| Column | Type | Null | Default |
|---|---|---|---|
| id | bigint |  | identity |
| draft | uuid |  |  |
| author | uuid |  |  |
| data | bytea |  |  |
| at | timestamp with time zone |  | now() |

- FOREIGN KEY (author) REFERENCES people(id)
- FOREIGN KEY (draft) REFERENCES wiki_drafts(id) ON DELETE CASCADE
- PRIMARY KEY (id)
- CREATE INDEX wiki_draft_steps_draft ON wiki_draft_steps (draft, id)

## wiki_drafts

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  | gen_random_uuid() |
| page_id | uuid |  |  |
| revision | integer |  |  |
| published | bigint |  | 0 |
| started_at | timestamp with time zone |  | now() |

- FOREIGN KEY (page_id) REFERENCES wiki_pages(id) ON DELETE CASCADE
- PRIMARY KEY (id)
- UNIQUE (page_id)

## wiki_files

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  |  |
| page_id | uuid | yes |  |
| file_name | text |  |  |
| size_bytes | bigint |  |  |
| uploaded_by | uuid |  |  |
| created_at | timestamp with time zone |  | now() |
| media_type | text |  |  |
| sha256 | text |  |  |
| modified_ms | bigint | yes |  |
| version_of | uuid |  |  |
| version | integer |  | 1 |

- CHECK (((length(file_name) >= 1) AND (length(file_name) <= 200)))
- CHECK ((size_bytes >= 0))
- CHECK ((version > 0))
- FOREIGN KEY (page_id) REFERENCES wiki_pages(id)
- FOREIGN KEY (uploaded_by) REFERENCES people(id)
- PRIMARY KEY (id)
- CREATE INDEX wiki_files_draft ON wiki_files (created_at) WHERE (page_id IS NULL)
- CREATE INDEX wiki_files_page ON wiki_files (page_id)
- CREATE INDEX wiki_files_versions ON wiki_files (version_of)

## wiki_pages

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  | gen_random_uuid() |
| parent_id | uuid | yes |  |
| title | text |  |  |
| body | text |  | ''::text |
| revision | integer |  | 1 |
| updated_by | uuid |  |  |
| updated_at | timestamp with time zone |  | now() |
| deleted_at | timestamp with time zone | yes |  |
| deleted_by | uuid | yes |  |
| private_to | uuid | yes |  |
| created_by | uuid | yes |  |
| doc | tsvector | yes | (setweight(to_tsvector('english'::regconfig, title), 'A'::"char") \|\| to_tsvector('english'::regconfig, body)) |

- CHECK ((length(body) <= 500000))
- CHECK (((length(TRIM(BOTH FROM title)) >= 1) AND (length(TRIM(BOTH FROM title)) <= 200)))
- FOREIGN KEY (created_by) REFERENCES people(id)
- FOREIGN KEY (deleted_by) REFERENCES people(id)
- FOREIGN KEY (parent_id) REFERENCES wiki_pages(id)
- FOREIGN KEY (private_to) REFERENCES people(id)
- FOREIGN KEY (updated_by) REFERENCES people(id)
- PRIMARY KEY (id)
- CREATE INDEX wiki_pages_doc ON wiki_pages USING gin (doc) WHERE (deleted_at IS NULL)
- CREATE INDEX wiki_pages_private ON wiki_pages (private_to) WHERE (private_to IS NOT NULL)

## wiki_versions

| Column | Type | Null | Default |
|---|---|---|---|
| page_id | uuid |  |  |
| revision | integer |  |  |
| title | text |  |  |
| body | text |  |  |
| edited_by | uuid |  |  |
| edited_at | timestamp with time zone |  |  |
| private_to | uuid | yes |  |

- FOREIGN KEY (edited_by) REFERENCES people(id)
- FOREIGN KEY (page_id) REFERENCES wiki_pages(id) ON DELETE CASCADE
- FOREIGN KEY (private_to) REFERENCES people(id)
- PRIMARY KEY (page_id, revision)
