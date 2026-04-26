-- Rollback seed data

-- Delete in reverse dependency order
DELETE FROM journal_metrics WHERE user_id IN (
    SELECT id FROM journal_users WHERE email = 'super.user@ovasabi.studio'
);

DELETE FROM journal_topics WHERE user_id IN (
    SELECT id FROM journal_users WHERE email = 'super.user@ovasabi.studio'
);

DELETE FROM journal_entries WHERE user_id IN (
    SELECT id FROM journal_users WHERE email = 'super.user@ovasabi.studio'
);

DELETE FROM journal_sessions WHERE user_id IN (
    SELECT id FROM journal_users WHERE email = 'super.user@ovasabi.studio'
);

DELETE FROM journal_users WHERE email = 'super.user@ovasabi.studio';
