CREATE TABLE IF NOT EXISTS subscription_tags (
    id              BIGSERIAL PRIMARY KEY,
    subscription_id BIGINT NOT NULL REFERENCES subscriptions (id) ON DELETE CASCADE,
    name            TEXT NOT NULL,
    kind            TEXT NOT NULL CHECK (kind IN ('tag', 'filter')),
    UNIQUE (subscription_id, name, kind)
);

CREATE INDEX IF NOT EXISTS idx_sub_tags_sub_id ON subscription_tags (subscription_id);