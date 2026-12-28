-- description: Pilot's model lists are chat, general and reasoning; summaries use the first general model
-- migrate: up
DELETE FROM pilot_task_models WHERE task='summary';
-- migrate: down
DELETE FROM pilot_task_models WHERE task='reasoning';
