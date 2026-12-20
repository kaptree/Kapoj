ALTER TABLE public.code_runs
    ADD COLUMN IF NOT EXISTS expected_output text NOT NULL DEFAULT '';
