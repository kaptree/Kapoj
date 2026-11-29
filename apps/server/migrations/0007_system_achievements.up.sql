-- Replace configurable achievements with the code-owned catalog.
-- Unlocks are migrated to achievement_code; unknown legacy codes are dropped.
-- Already-issued coins and coin ledgers are intentionally preserved.

ALTER TABLE public.user_achievements ADD COLUMN achievement_code varchar(64);

UPDATE public.user_achievements ua
SET achievement_code = CASE a.code
    WHEN 'first-ac' THEN 'solve.first'
    WHEN 'first-contest' THEN 'contest.first'
END
FROM public.achievements a
WHERE ua.achievement_id = a.id;

DELETE FROM public.user_achievements WHERE achievement_code IS NULL;

UPDATE public.titles
SET unlock_condition_json = jsonb_set(unlock_condition_json, '{achievementCode}', to_jsonb('solve.first'::text))
WHERE unlock_condition_type = 'achievement'
  AND unlock_condition_json ->> 'achievementCode' = 'first-ac';

UPDATE public.titles
SET unlock_condition_json = jsonb_set(unlock_condition_json, '{achievementCode}', to_jsonb('contest.first'::text))
WHERE unlock_condition_type = 'achievement'
  AND unlock_condition_json ->> 'achievementCode' = 'first-contest';

DROP INDEX IF EXISTS public.uniq_user_achievements;
ALTER TABLE public.user_achievements DROP COLUMN achievement_id;
ALTER TABLE public.user_achievements ALTER COLUMN achievement_code SET NOT NULL;
CREATE UNIQUE INDEX uniq_user_achievements_code
    ON public.user_achievements (user_id, achievement_code);

DROP TABLE public.achievements;

CREATE TABLE public.achievement_backfill_state (
    id smallint PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    last_user_id bigint NOT NULL DEFAULT 0,
    completed_at timestamptz,
    updated_at timestamptz NOT NULL DEFAULT now()
);
INSERT INTO public.achievement_backfill_state (id) VALUES (1);

CREATE INDEX idx_submissions_user_status ON public.submissions (user_id, status);

DELETE FROM public.role_permissions
WHERE permission_id IN (SELECT id FROM public.permissions WHERE code = 'gamification.achievement.manage');
DELETE FROM public.permissions WHERE code = 'gamification.achievement.manage';
