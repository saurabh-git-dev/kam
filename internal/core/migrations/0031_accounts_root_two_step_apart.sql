-- description: Two-step for Root is its own rule; where everyone had to use it, Root keeps having to
-- migrate: up
UPDATE instance_settings SET root_two_step=true WHERE two_step_required;
-- migrate: down
-- Before this, the rule for everyone covered Root too, so the Root flag set here changes nothing there.
SELECT 1;
