ALTER TABLE public.site_settings
    DROP COLUMN IF EXISTS about_json,
    DROP COLUMN IF EXISTS thanks_json,
    DROP COLUMN IF EXISTS thanks_qr_content_type,
    DROP COLUMN IF EXISTS thanks_qr_key,
    DROP COLUMN IF EXISTS site_version;
