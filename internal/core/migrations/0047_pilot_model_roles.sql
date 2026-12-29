-- description: Pilot's model lists become roles: general is main, reasoning is advisor, and collector is new
-- migrate: up
UPDATE pilot_task_models SET task='main' WHERE task='general';
UPDATE pilot_task_models SET task='advisor' WHERE task='reasoning';
UPDATE pilot_requests SET model_list='main' WHERE model_list='general';
UPDATE pilot_requests SET model_list='advisor' WHERE model_list='reasoning';
-- The advisor is asked without a sub session, so its limit no longer depends on theirs.
ALTER TABLE pilot_settings DROP CONSTRAINT pilot_settings_reasoning_at_once_check;
ALTER TABLE pilot_settings RENAME COLUMN reasoning_at_once TO advisor_at_once;
ALTER TABLE pilot_settings RENAME COLUMN reasoning_minutes TO collector_minutes;
ALTER TABLE pilot_settings RENAME CONSTRAINT pilot_settings_reasoning_minutes_check TO pilot_settings_collector_minutes_check;
ALTER TABLE pilot_settings ADD CONSTRAINT pilot_settings_advisor_at_once_check CHECK (((advisor_at_once >= 0) AND (advisor_at_once <= 20)));
-- migrate: down
DELETE FROM pilot_task_models WHERE task='collector';
UPDATE pilot_task_models SET task='general' WHERE task='main';
UPDATE pilot_task_models SET task='reasoning' WHERE task='advisor';
UPDATE pilot_requests SET model_list='general' WHERE model_list IN ('main','collector');
UPDATE pilot_requests SET model_list='reasoning' WHERE model_list='advisor';
ALTER TABLE pilot_settings DROP CONSTRAINT pilot_settings_advisor_at_once_check;
ALTER TABLE pilot_settings RENAME CONSTRAINT pilot_settings_collector_minutes_check TO pilot_settings_reasoning_minutes_check;
ALTER TABLE pilot_settings RENAME COLUMN collector_minutes TO reasoning_minutes;
ALTER TABLE pilot_settings RENAME COLUMN advisor_at_once TO reasoning_at_once;
UPDATE pilot_settings SET reasoning_at_once=least(reasoning_at_once,sub_sessions);
ALTER TABLE pilot_settings ADD CONSTRAINT pilot_settings_reasoning_at_once_check CHECK (((reasoning_at_once >= 0) AND (reasoning_at_once <= sub_sessions)));
