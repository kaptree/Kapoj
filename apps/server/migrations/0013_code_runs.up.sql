CREATE TABLE public.code_runs (
    id bigserial PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES public.users(id) ON DELETE RESTRICT,
    problem_id bigint NOT NULL REFERENCES public.problems(id) ON DELETE RESTRICT,
    contest_id bigint REFERENCES public.contests(id) ON DELETE RESTRICT,
    language character varying(20) NOT NULL,
    mode character varying(20) NOT NULL,
    source_code text NOT NULL,
    stdin text NOT NULL DEFAULT '',
    status character varying(30) NOT NULL DEFAULT 'pending',
    result jsonb NOT NULL DEFAULT '{}'::jsonb,
    error_message text NOT NULL DEFAULT '',
    time_used_ms bigint NOT NULL DEFAULT 0,
    cpu_time_ms bigint NOT NULL DEFAULT 0,
    memory_used_kb bigint NOT NULL DEFAULT 0,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    completed_at timestamp with time zone
);

CREATE INDEX idx_code_runs_user_created
    ON public.code_runs (user_id, created_at DESC);

CREATE INDEX idx_code_runs_problem_created
    ON public.code_runs (problem_id, created_at DESC);

CREATE INDEX idx_code_runs_status_created
    ON public.code_runs (status, created_at);
