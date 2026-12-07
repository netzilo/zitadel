-- Databases created by older versions declare created_at as TIMESTAMPTZ(6), while
-- the push functions return NOW() as TIMESTAMPTZ. A typmod change only, no rewrite.
DO $$ BEGIN
    IF (
        SELECT atttypmod <> -1
        FROM pg_attribute
        WHERE attrelid = 'eventstore.events2'::REGCLASS
        AND attname = 'created_at'
    ) THEN
        ALTER TABLE eventstore.events2 ALTER COLUMN created_at TYPE TIMESTAMPTZ;
    END IF;
END $$;
