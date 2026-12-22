-- description: Slack's default rule tells of replies to one's comments
-- needs: core/0025_notifications_reply_reaction
-- migrate: up
UPDATE notification_rules r SET events=r.events||'{reply}'
FROM notification_places d WHERE d.id=r.place_id AND d.person_id IS NULL AND d.provider='slack' AND r.position=0
 AND NOT 'reply'=ANY(r.events);

-- migrate: down
UPDATE notification_rules r SET events=array_remove(r.events,'reply')
FROM notification_places d WHERE d.id=r.place_id AND d.person_id IS NULL AND d.provider='slack' AND r.position=0
 AND r.events<>'{reply}';
