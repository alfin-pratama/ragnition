-- Drop the new table
DROP TABLE IF EXISTS knowledge_chunks;

-- Optionally recreate the old table if needed
CREATE TABLE knowledge_base (
    id SERIAL PRIMARY KEY,
    content TEXT NOT NULL,
    embedding vector (768)
);

CREATE INDEX ON knowledge_base USING ivfflat (embedding vector_cosine_ops);