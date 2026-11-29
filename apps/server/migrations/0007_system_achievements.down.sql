-- Best-effort structural rollback. Achievement unlock codes and the old
-- configurable definitions are not reconstructed.

CREATE TABLE achievements (
    id bigint PRIMARY KEY,
    code varchar(64) NOT NULL,
    name varchar(100) NOT NULL,
    description varchar(500) NOT NULL DEFAULT '',
    icon_url varchar(512) NOT NULL DEFAULT '',
    condition_type varchar(20) NOT NULL,
    condition_config_json jsonb NOT NULL DEFAULT '{}'::jsonb,
    reward_coins bigint NOT NULL DEFAULT 0,
    reward_badge_id bigint,
    sort_order integer NOT NULL DEFAULT 0,
    is_active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

ALTER TABLE user_achievements ADD COLUMN achievement_id bigint;
DROP INDEX IF EXISTS uniq_user_achievements_code;
ALTER TABLE user_achievements DROP COLUMN achievement_code;
CREATE UNIQUE INDEX uniq_user_achievements
    ON user_achievements (user_id, achievement_id);

DROP TABLE IF EXISTS achievement_backfill_state;
DROP INDEX IF EXISTS idx_submissions_user_status;
