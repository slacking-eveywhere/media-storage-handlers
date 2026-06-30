-- Database-side routines. Every SQL operation the application performs lives
-- here; the Go code only invokes these functions. All definitions use CREATE OR
-- REPLACE so loading them is idempotent and safe to run on every startup.

-- Upsert a watched folder by its root path and return its id.
CREATE OR REPLACE FUNCTION msh_upsert_folder(p_name text, p_root_path text, p_media_type text)
RETURNS integer AS $$
DECLARE
    v_id integer;
BEGIN
    INSERT INTO watched_folders (name, root_path, media_type)
    VALUES (p_name, p_root_path, p_media_type)
    ON CONFLICT (root_path)
    DO UPDATE SET name = EXCLUDED.name, media_type = EXCLUDED.media_type
    RETURNING id INTO v_id;
    RETURN v_id;
END;
$$ LANGUAGE plpgsql;

-- List every watched folder ordered by name.
CREATE OR REPLACE FUNCTION msh_list_folders()
RETURNS TABLE (id integer, name text, root_path text, media_type text) AS $$
    SELECT id, name, root_path, media_type
    FROM watched_folders
    ORDER BY name;
$$ LANGUAGE sql STABLE;

-- Change the media TYPE of a watched folder.
CREATE OR REPLACE FUNCTION msh_set_folder_type(p_id integer, p_media_type text)
RETURNS void AS $$
    UPDATE watched_folders SET media_type = p_media_type WHERE id = p_id;
$$ LANGUAGE sql;

-- Delete a watched folder (its items cascade).
CREATE OR REPLACE FUNCTION msh_delete_folder(p_id integer)
RETURNS void AS $$
    DELETE FROM watched_folders WHERE id = p_id;
$$ LANGUAGE sql;

-- Atomically replace all items of a folder with the supplied JSON array. Each
-- element is an object: {type, title, path, size, mod_time, meta}. Returns the
-- number of rows written. Runs in a single statement, hence atomically.
CREATE OR REPLACE FUNCTION msh_replace_items(p_folder_id integer, p_items jsonb)
RETURNS integer AS $$
DECLARE
    v_count integer;
BEGIN
    DELETE FROM media_items WHERE folder_id = p_folder_id;

    INSERT INTO media_items (folder_id, media_type, title, path, size, mod_time, meta)
    SELECT
        p_folder_id,
        e ->> 'type',
        e ->> 'title',
        e ->> 'path',
        COALESCE((e ->> 'size')::bigint, 0),
        CASE
            WHEN COALESCE(e ->> 'mod_time', '') = '' THEN NULL
            ELSE (e ->> 'mod_time')::timestamptz
        END,
        COALESCE(e -> 'meta', '{}'::jsonb)
    FROM jsonb_array_elements(COALESCE(p_items, '[]'::jsonb)) AS e
    ON CONFLICT (path) DO UPDATE SET
        folder_id  = EXCLUDED.folder_id,
        media_type = EXCLUDED.media_type,
        title      = EXCLUDED.title,
        size       = EXCLUDED.size,
        mod_time   = EXCLUDED.mod_time,
        meta       = EXCLUDED.meta,
        updated_at = now();

    GET DIAGNOSTICS v_count = ROW_COUNT;
    RETURN v_count;
END;
$$ LANGUAGE plpgsql;

-- Return the items of a folder ordered by title.
CREATE OR REPLACE FUNCTION msh_items_by_folder(p_folder_id integer)
RETURNS TABLE (media_type text, title text, path text, size bigint, mod_time timestamptz, meta jsonb) AS $$
    SELECT media_type, title, path, size, COALESCE(mod_time, 'epoch'::timestamptz), meta
    FROM media_items
    WHERE folder_id = p_folder_id
    ORDER BY title;
$$ LANGUAGE sql STABLE;

-- Return every item of a given media type ordered by title.
CREATE OR REPLACE FUNCTION msh_items_by_type(p_media_type text)
RETURNS TABLE (media_type text, title text, path text, size bigint, mod_time timestamptz, meta jsonb) AS $$
    SELECT media_type, title, path, size, COALESCE(mod_time, 'epoch'::timestamptz), meta
    FROM media_items
    WHERE media_type = p_media_type
    ORDER BY title;
$$ LANGUAGE sql STABLE;
