-- description: A file to attach that came from a session says so as session in the saved fields of an action
-- migrate: up
UPDATE pilot_actions a SET input = (
    SELECT jsonb_agg(CASE WHEN jsonb_typeof(f -> 'file') = 'object' AND f -> 'file' ? 'chat'
        THEN jsonb_set(f, '{file}', (f -> 'file') - 'chat' || jsonb_build_object('session', f -> 'file' -> 'chat')) ELSE f END ORDER BY n)
    FROM jsonb_array_elements(a.input) WITH ORDINALITY AS x (f, n))
WHERE jsonb_typeof(a.input) = 'array' AND jsonb_path_exists(a.input, '$[*].file.chat');
-- migrate: down
UPDATE pilot_actions a SET input = (
    SELECT jsonb_agg(CASE WHEN jsonb_typeof(f -> 'file') = 'object' AND f -> 'file' ? 'session'
        THEN jsonb_set(f, '{file}', (f -> 'file') - 'session' || jsonb_build_object('chat', f -> 'file' -> 'session')) ELSE f END ORDER BY n)
    FROM jsonb_array_elements(a.input) WITH ORDINALITY AS x (f, n))
WHERE jsonb_typeof(a.input) = 'array' AND jsonb_path_exists(a.input, '$[*].file.session');
