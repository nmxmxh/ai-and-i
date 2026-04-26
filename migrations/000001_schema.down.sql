-- AI&I Schema Rollback

DROP VIEW IF EXISTS journal_user_csi_history;
DROP VIEW IF EXISTS journal_session_summaries;

DROP TRIGGER IF EXISTS trigger_update_user_stats ON journal_entries;
DROP TRIGGER IF EXISTS trigger_update_session_metrics ON journal_entries;

DROP FUNCTION IF EXISTS update_user_stats();
DROP FUNCTION IF EXISTS update_session_metrics();

DROP TABLE IF EXISTS journal_topics;
DROP TABLE IF EXISTS journal_metrics;
DROP TABLE IF EXISTS journal_entries;
DROP TABLE IF EXISTS journal_sessions;
DROP TABLE IF EXISTS refresh_tokens;
DROP TABLE IF EXISTS password_reset_tokens;
DROP TABLE IF EXISTS user_api_keys;
DROP TABLE IF EXISTS journal_users;
DROP TABLE IF EXISTS user_roles;

DROP EXTENSION IF EXISTS vector;
DROP EXTENSION IF EXISTS pgcrypto;
DROP EXTENSION IF EXISTS "uuid-ossp";
