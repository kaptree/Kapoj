-- Replace configurable achievements with the code-owned catalog.
-- Unlocks are migrated to achievement_code; unknown legacy codes are dropped.
-- Already-issued coins and coin ledgers are intentionally preserved.

ALTER TABLE user_achievements ADD COLUMN achievement_code varchar(64);

UPDATE user_achievements ua
SET achievement_code = CASE a.code
    WHEN 'first-ac' THEN 'solve.first'
    WHEN 'first-contest' THEN 'contest.first'
END
FROM achievements a
WHERE ua.achievement_id = a.id;

DELETE FROM user_achievements WHERE achievement_code IS NULL;

UPDATE titles
SET unlock_condition_json = jsonb_set(unlock_condition_json, '{achievementCode}', to_jsonb('solve.first'::text))
WHERE unlock_condition_type = 'achievement'
  AND unlock_condition_json ->> 'achievementCode' = 'first-ac';

UPDATE titles
SET unlock_condition_json = jsonb_set(unlock_condition_json, '{achievementCode}', to_jsonb('contest.first'::text))
WHERE unlock_condition_type = 'achievement'
  AND unlock_condition_json ->> 'achievementCode' = 'first-contest';

DROP INDEX IF EXISTS uniq_user_achievements;
ALTER TABLE user_achievements DROP COLUMN achievement_id;
ALTER TABLE user_achievements ALTER COLUMN achievement_code SET NOT NULL;
CREATE UNIQUE INDEX uniq_user_achievements_code
    ON user_achievements (user_id, achievement_code);

DROP TABLE achievements;

CREATE TABLE achievement_backfill_state (
    id smallint PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    last_user_id bigint NOT NULL DEFAULT 0,
    completed_at timestamptz,
    updated_at timestamptz NOT NULL DEFAULT now()
);
INSERT INTO achievement_backfill_state (id) VALUES (1);

CREATE INDEX idx_submissions_user_status ON submissions (user_id, status);

DELETE FROM role_permissions
WHERE permission_id IN (SELECT id FROM permissions WHERE code = 'gamification.achievement.manage');
DELETE FROM permissions WHERE code = 'gamification.achievement.manage';
