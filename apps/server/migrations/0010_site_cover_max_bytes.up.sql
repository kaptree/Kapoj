ALTER TABLE public.site_settings
    ADD COLUMN cover_max_bytes bigint NOT NULL DEFAULT 2097152;
