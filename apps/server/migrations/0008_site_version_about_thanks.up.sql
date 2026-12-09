ALTER TABLE public.site_settings
    ADD COLUMN site_version varchar(20) NOT NULL DEFAULT 'V1.0',
    ADD COLUMN thanks_qr_key varchar(255) NOT NULL DEFAULT '',
    ADD COLUMN thanks_qr_content_type varchar(100) NOT NULL DEFAULT '',
    ADD COLUMN thanks_json jsonb NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN about_json jsonb NOT NULL DEFAULT '{}'::jsonb;
