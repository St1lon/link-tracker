CREATE TABLE IF NOT EXISTS chats (
    id      BIGSERIAL PRIMARY KEY,
    chat_id BIGINT NOT NULL UNIQUE
);

CREATE INDEX IF NOT EXISTS idx_chats_chat_id ON chats (chat_id);