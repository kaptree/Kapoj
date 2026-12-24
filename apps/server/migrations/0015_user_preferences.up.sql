CREATE TABLE public.user_preferences (
    user_id bigint PRIMARY KEY REFERENCES public.users(id) ON DELETE CASCADE,
    theme character varying(10) NOT NULL DEFAULT 'dark',
    default_language character varying(20) NOT NULL DEFAULT 'cpp',
    code_templates jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    updated_at timestamp with time zone NOT NULL DEFAULT now()
);
