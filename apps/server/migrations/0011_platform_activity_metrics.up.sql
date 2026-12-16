CREATE TABLE public.site_daily_visit_ips (
    visit_date date NOT NULL,
    ip character varying(45) NOT NULL,
    created_at timestamp with time zone NOT NULL
);

ALTER TABLE ONLY public.site_daily_visit_ips
    ADD CONSTRAINT site_daily_visit_ips_pkey PRIMARY KEY (visit_date, ip);

ALTER TABLE public.user_login_days
    ADD COLUMN login_count bigint DEFAULT 1 NOT NULL;
