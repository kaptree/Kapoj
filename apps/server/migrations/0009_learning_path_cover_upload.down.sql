ALTER TABLE public.learning_paths
    DROP COLUMN IF EXISTS cover_content_type,
    DROP COLUMN IF EXISTS cover_key;
