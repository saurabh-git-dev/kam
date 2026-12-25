-- description: Saved chats in kam's own message blocks
-- migrate: up
-- Each block of Anthropic's format becomes one of kam's, in its place. What kam doesn't read of a block stays in "own",
-- for the provider that wrote it, and comes back on the way down. A web lookup keeps its block of what was asked there,
-- and reads what was found from its result in the same message; that result stays a block that only its provider reads.
-- Only Claude's lookups have IDs that start with srvtoolu_; the others are OpenAI's, which reads none of it. The input
-- of a call and the blocks kept whole are copied as text, because jsonb would reorder their keys.
UPDATE pilot_messages m SET content = (
    SELECT json_agg((left(CASE WHEN t.kind = 'call'
            THEN json_build_object('kind', 'call', 'id', o->'id', 'name', o->'name', 'input', oj->'input')::text
            ELSE k.block::text END, -1)
        || CASE WHEN k.rest = '{}'::jsonb THEN '}'
            ELSE ', "own": ' || json_build_object('provider', CASE
                WHEN (o->>'type' = 'server_tool_use' OR o ? 'tool_use_id' AND o->>'type' <> 'tool_result')
                    AND coalesce(o->>'id', o->>'tool_use_id') NOT LIKE 'srvtoolu\_%' THEN 'openai' ELSE 'anthropic' END,
                'data', CASE WHEN t.kind IN ('search', 'page', 'opaque') THEN oj ELSE k.rest::json END)::text || '}' END)::json
        ORDER BY b.at)
    FROM ROWS FROM (jsonb_array_elements(m.content::jsonb), json_array_elements(m.content)) WITH ORDINALITY b(o, oj, at)
    CROSS JOIN LATERAL (SELECT CASE
        WHEN o->>'type' = 'text' AND jsonb_typeof(o->'text') = 'string' THEN 'text'
        WHEN o->>'type' = 'thinking' AND jsonb_typeof(o->'thinking') = 'string' THEN 'thought'
        WHEN o->>'type' = 'tool_use' THEN 'call'
        WHEN o->>'type' = 'tool_result' AND coalesce(jsonb_typeof(o->'content'), 'string') = 'string' THEN 'result'
        WHEN o->>'type' = 'server_tool_use' AND o->>'name' = 'web_search' THEN 'search'
        WHEN o->>'type' = 'server_tool_use' AND o->>'name' = 'web_fetch' THEN 'page'
        ELSE 'opaque' END AS kind,
        (SELECT r FROM jsonb_array_elements(m.content::jsonb) r
            WHERE r->>'type' IN ('web_search_tool_result', 'web_fetch_tool_result') AND r->>'tool_use_id' = o->>'id' LIMIT 1) AS answer) t
    CROSS JOIN LATERAL (SELECT
        CASE t.kind
            WHEN 'text' THEN jsonb_build_object('kind', 'text')
                || CASE WHEN o->>'text' <> '' THEN jsonb_build_object('text', o->'text') ELSE '{}'::jsonb END
            WHEN 'thought' THEN jsonb_build_object('kind', 'thought')
                || CASE WHEN o->>'thinking' <> '' THEN jsonb_build_object('text', o->'thinking') ELSE '{}'::jsonb END
            WHEN 'result' THEN jsonb_build_object('kind', 'result', 'id', o->'tool_use_id')
                || CASE WHEN o->>'content' <> '' THEN jsonb_build_object('text', o->'content') ELSE '{}'::jsonb END
                || CASE WHEN o->'is_error' = 'true'::jsonb THEN '{"failed":true}'::jsonb ELSE '{}'::jsonb END
            WHEN 'search' THEN jsonb_build_object('kind', 'search', 'id', o->'id')
                || CASE WHEN o->'input'->>'query' <> '' THEN jsonb_build_object('query', o->'input'->'query') ELSE '{}'::jsonb END
                || CASE WHEN t.answer IS NULL THEN '{"pending":true}'::jsonb
                    WHEN jsonb_typeof(t.answer->'content') <> 'array' THEN '{"failed":true}'::jsonb
                    WHEN jsonb_array_length(t.answer->'content') = 0 THEN '{}'::jsonb
                    ELSE jsonb_build_object('found', (SELECT jsonb_agg(jsonb_build_object('url', f->'url')
                        || CASE WHEN f->>'title' <> '' THEN jsonb_build_object('title', f->'title') ELSE '{}'::jsonb END ORDER BY i)
                        FROM jsonb_array_elements(t.answer->'content') WITH ORDINALITY f(f, i))) END
            WHEN 'page' THEN jsonb_build_object('kind', 'page', 'id', o->'id')
                || CASE WHEN o->'input'->>'url' <> '' THEN jsonb_build_object('url', o->'input'->'url') ELSE '{}'::jsonb END
                || CASE WHEN t.answer IS NULL THEN '{"pending":true}'::jsonb
                    WHEN t.answer->'content'->>'type' IS DISTINCT FROM 'web_fetch_result' THEN '{"failed":true}'::jsonb
                    WHEN t.answer->'content'->'content'->>'title' <> ''
                        THEN jsonb_build_object('title', t.answer->'content'->'content'->'title')
                    ELSE '{}'::jsonb END
            ELSE jsonb_build_object('kind', 'opaque') END AS block,
        CASE t.kind
            WHEN 'text' THEN o - 'type' - 'text'
            WHEN 'thought' THEN o - 'type' - 'thinking'
            WHEN 'call' THEN o - 'type' - 'id' - 'name' - 'input'
            WHEN 'result' THEN o - 'type' - 'tool_use_id' - CASE WHEN o->>'content' <> '' THEN 'content' ELSE '' END
                - CASE WHEN o->'is_error' = 'true'::jsonb THEN 'is_error' ELSE '' END
            ELSE o END AS rest) k
)
WHERE EXISTS (SELECT 1 FROM jsonb_array_elements(m.content::jsonb) e WHERE e ? 'type');

-- migrate: down
-- Each of kam's blocks becomes Anthropic's again, with its own data put back. A lookup without it was written by OpenAI
-- after the way up, and is written as OpenAI's lookups were before: what was asked, then what was found.
UPDATE pilot_messages m SET content = (
    SELECT json_agg(x.block ORDER BY b.at, x.part)
    FROM ROWS FROM (jsonb_array_elements(m.content::jsonb), json_array_elements(m.content)) WITH ORDINALITY b(n, nj, at)
    CROSS JOIN LATERAL (SELECT coalesce(n->'own'->'data', '{}'::jsonb) AS own) d
    CROSS JOIN LATERAL (
        SELECT 1 AS part, CASE
            WHEN n->>'kind' = 'text' THEN (jsonb_build_object('type', 'text', 'text', coalesce(n->'text', '""'::jsonb)) || d.own)::json
            WHEN n->>'kind' = 'thought' THEN (jsonb_build_object('type', 'thinking', 'thinking', coalesce(n->'text', '""'::jsonb)) || d.own)::json
            WHEN n->>'kind' = 'call' THEN (left(json_build_object('type', 'tool_use', 'id', n->'id', 'name', n->'name', 'input', nj->'input')::text, -1)
                || CASE WHEN d.own = '{}'::jsonb THEN '}' ELSE ', ' || substr(d.own::text, 2) END)::json
            WHEN n->>'kind' = 'result' THEN (jsonb_build_object('type', 'tool_result', 'tool_use_id', n->'id')
                || CASE WHEN n ? 'text' THEN jsonb_build_object('content', n->'text') ELSE '{}'::jsonb END
                || CASE WHEN n->'failed' = 'true'::jsonb THEN '{"is_error":true}'::jsonb ELSE '{}'::jsonb END || d.own)::json
            WHEN n ? 'own' THEN nj->'own'->'data'
            WHEN n->>'kind' = 'search' THEN json_build_object('type', 'server_tool_use', 'id', n->'id', 'name', 'web_search',
                'input', json_build_object('query', coalesce(n->'query', '""'::jsonb)))
            WHEN n->>'kind' = 'page' THEN json_build_object('type', 'server_tool_use', 'id', n->'id', 'name', 'web_fetch',
                'input', json_build_object('url', coalesce(n->'url', '""'::jsonb)))
            ELSE nj END AS block
        UNION ALL
        SELECT 2, (CASE WHEN n->>'kind' = 'page' THEN jsonb_build_object('type', 'web_fetch_tool_result', 'tool_use_id', n->'id', 'content',
                CASE WHEN n->'failed' = 'true'::jsonb THEN '{"type":"web_fetch_tool_error","error_code":"unavailable"}'::jsonb
                    ELSE jsonb_build_object('type', 'web_fetch_result', 'url', coalesce(n->'url', '""'::jsonb)) END)
            ELSE jsonb_build_object('type', 'web_search_tool_result', 'tool_use_id', n->'id', 'content',
                CASE WHEN n->'failed' = 'true'::jsonb THEN '{"type":"web_search_tool_result_error","error_code":"unavailable"}'::jsonb
                    ELSE (SELECT coalesce(jsonb_agg(jsonb_build_object('type', 'web_search_result', 'url', f->'url',
                        'title', coalesce(f->'title', '""'::jsonb)) ORDER BY i), '[]'::jsonb)
                        FROM jsonb_array_elements(n->'found') WITH ORDINALITY f(f, i)) END) END)::json
        WHERE n->>'kind' IN ('search', 'page') AND NOT n ? 'own' AND n->'pending' IS DISTINCT FROM 'true'::jsonb
    ) x
)
WHERE EXISTS (SELECT 1 FROM jsonb_array_elements(m.content::jsonb) e WHERE e ? 'kind');
