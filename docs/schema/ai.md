# Ai

An empty limit, ability or price is unknown, which is not the same as none. Prices are US dollars per million tokens.

Made from the migrations of `internal/core/migrations/*_ai_*.sql`. Written by
`KAM_UPDATE_SCHEMA_DOCS=1 bash scripts/test-db.sh -run TestMigrations ./test/database`.

## ai_models

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  | gen_random_uuid() |
| provider | text |  |  |
| model | text |  |  |
| name | text |  | ''::text |
| context_window | integer | yes |  |
| max_input_tokens | integer | yes |  |
| max_output_tokens | integer | yes |  |
| effort_levels | jsonb | yes |  |
| tools | boolean | yes |  |
| vision | boolean | yes |  |
| input_price | double precision | yes |  |
| output_price | double precision | yes |  |
| cache_read_price | double precision | yes |  |
| cache_write_price | double precision | yes |  |
| price_tiers | jsonb |  | '[]'::jsonb |
| enabled | boolean |  | false |
| origin | text |  | 'manual'::text |
| updated_at | timestamp with time zone |  | now() |

- CHECK (((length(model) >= 1) AND (length(model) <= 200)))
- CHECK ((length(name) <= 200))
- CHECK (((NOT enabled) OR ((input_price IS NOT NULL) AND (output_price IS NOT NULL))))
- PRIMARY KEY (id)
- UNIQUE (provider, model)
