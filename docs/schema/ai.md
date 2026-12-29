# Ai

The models each provider offers. An empty limit, ability or price is unknown, which is not the same as none. Prices

Made from the migrations of `internal/core/migrations/*_ai_*.sql`. Written by
`KAM_UPDATE_SCHEMA_DOCS=1 bash scripts/test-db.sh -run TestMigrations ./test/database`.

```mermaid
erDiagram
    ai_accounts }o--|| ai_account_models : "account_id"
    ai_accounts }o--|| ai_usage : "ai_account_id"
    ai_models }o--|| ai_account_models : "model_id"
```

## ai_account_models

| Column | Type | Null | Default |
|---|---|---|---|
| account_id | uuid |  |  |
| model_id | uuid |  |  |

- FOREIGN KEY (account_id) REFERENCES ai_accounts(id) ON DELETE CASCADE
- FOREIGN KEY (model_id) REFERENCES ai_models(id) ON DELETE CASCADE
- PRIMARY KEY (account_id, model_id)
- CREATE INDEX ai_account_models_model ON ai_account_models (model_id)

## ai_accounts

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  | gen_random_uuid() |
| provider | text |  |  |
| name | text |  |  |
| sealed_key | bytea |  |  |
| key_hint | text |  |  |
| all_models | boolean |  | true |
| enabled | boolean |  | true |
| position | integer |  |  |
| failed_at | timestamp with time zone | yes |  |
| failure | text |  | ''::text |
| created_at | timestamp with time zone |  | now() |

- CHECK (((char_length(name) >= 1) AND (char_length(name) <= 40)))
- CHECK ((sealed_key <> '\x'::bytea))
- PRIMARY KEY (id)
- UNIQUE (provider, name)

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
| builtin_tools | jsonb | yes |  |
| compact_at | integer | yes |  |

- CHECK (((length(model) >= 1) AND (length(model) <= 200)))
- CHECK ((length(name) <= 200))
- CHECK (((NOT enabled) OR ((input_price IS NOT NULL) AND (output_price IS NOT NULL))))
- PRIMARY KEY (id)
- UNIQUE (provider, model)

## ai_usage

| Column | Type | Null | Default |
|---|---|---|---|
| id | bigint |  | identity |
| provider | text |  |  |
| model | text |  |  |
| ai_account_id | uuid | yes |  |
| effort | text |  | ''::text |
| status | text |  |  |
| failure | text |  | ''::text |
| input_tokens | bigint | yes |  |
| output_tokens | bigint | yes |  |
| cache_read_tokens | bigint | yes |  |
| cache_write_tokens | bigint | yes |  |
| input_price | double precision | yes |  |
| output_price | double precision | yes |  |
| cache_read_price | double precision | yes |  |
| cache_write_price | double precision | yes |  |
| cost | double precision | yes |  |
| duration_ms | bigint | yes |  |
| created_at | timestamp with time zone |  | now() |
| failure_detail | text |  | ''::text |
| tool_calls | jsonb | yes |  |
| tool_cost | double precision | yes |  |

- FOREIGN KEY (ai_account_id) REFERENCES ai_accounts(id) ON DELETE SET NULL
- PRIMARY KEY (id)
- CREATE INDEX ai_usage_period ON ai_usage (created_at)
