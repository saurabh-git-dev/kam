-- description: Drop when an item action's receipt came: nothing reads it
-- needs: core/0034_drop_unused
-- migrate: up
ALTER TABLE slack_item_action_receipts DROP COLUMN received_at;

-- migrate: down
ALTER TABLE slack_item_action_receipts ADD COLUMN received_at timestamp with time zone DEFAULT now() NOT NULL;
