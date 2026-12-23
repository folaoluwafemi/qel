-- Automatic chat memory. The cursor is an insert-ordered sequence, not a timestamp: a message
-- that arrives while a pass is running always sorts after what that pass read.
ALTER TABLE messages ADD COLUMN seq BIGSERIAL;
CREATE INDEX idx_messages_conversation_seq ON messages (conversation_id, seq);

ALTER TABLE conversations
    ADD COLUMN remember BOOLEAN NOT NULL DEFAULT TRUE,
    ADD COLUMN remembered_seq BIGINT NOT NULL DEFAULT 0,
    -- Hindsight documents written from this conversation, so they can all be forgotten.
    ADD COLUMN memory_docs TEXT[] NOT NULL DEFAULT '{}',
    ADD COLUMN memory_failures INT NOT NULL DEFAULT 0;
