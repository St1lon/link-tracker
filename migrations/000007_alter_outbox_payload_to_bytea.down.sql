ALTER TABLE outbox_events
    ALTER COLUMN payload TYPE JSONB
    USING to_jsonb(encode(payload, 'base64'));


