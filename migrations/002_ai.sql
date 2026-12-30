-- Enable pgvector (requires pgvector image, see docker-compose below)
CREATE EXTENSION IF NOT EXISTS vector;

-- AI conversation config per room
CREATE TABLE IF NOT EXISTS room_ai_config (
    room_id BIGINT PRIMARY KEY REFERENCES rooms(id) ON DELETE CASCADE,
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    system_prompt TEXT NOT NULL DEFAULT 'You are a helpful assistant.',
    model TEXT NOT NULL DEFAULT 'gpt-4o-mini',
    temperature REAL NOT NULL DEFAULT 0.7,
    top_k INT NOT NULL DEFAULT 5,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Embeddings of messages (for RAG retrieval)
CREATE TABLE IF NOT EXISTS message_embeddings (
    message_id BIGINT PRIMARY KEY REFERENCES messages(id) ON DELETE CASCADE,
    room_id BIGINT NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    embedding vector(1536) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_msg_emb_room
    ON message_embeddings(room_id);

CREATE INDEX IF NOT EXISTS idx_msg_emb_vec
    ON message_embeddings USING ivfflat (embedding vector_cosine_ops)
    WITH (lists = 100);