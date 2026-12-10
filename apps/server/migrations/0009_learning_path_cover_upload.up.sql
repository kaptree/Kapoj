ALTER TABLE public.learning_paths
    ADD COLUMN cover_key varchar(255) NOT NULL DEFAULT '',
    ADD COLUMN cover_content_type varchar(100) NOT NULL DEFAULT '';
