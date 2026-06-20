ALTER TABLE outbox_events
    ALTER COLUMN payload TYPE BYTEA
    USING convert_to(payload::text, 'UTF8');

