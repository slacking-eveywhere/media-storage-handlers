CREATE TABLE IF NOT EXISTS watched_folders (
    id         SERIAL PRIMARY KEY,
    name       TEXT NOT NULL,
    root_path  TEXT NOT NULL UNIQUE,
    media_type TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS media_items (
    id         SERIAL PRIMARY KEY,
    folder_id  INTEGER REFERENCES watched_folders(id) ON DELETE CASCADE,
    media_type TEXT NOT NULL,
    title      TEXT NOT NULL,
    path       TEXT NOT NULL UNIQUE,
    size       BIGINT NOT NULL DEFAULT 0,
    mod_time   TIMESTAMPTZ,
    meta       JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS media_items_type_idx ON media_items (media_type);
CREATE INDEX IF NOT EXISTS media_items_folder_idx ON media_items (folder_id);
