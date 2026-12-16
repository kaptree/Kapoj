ALTER TABLE public.site_daily_visit_ips
    ADD COLUMN visit_count bigint NOT NULL DEFAULT 1;
