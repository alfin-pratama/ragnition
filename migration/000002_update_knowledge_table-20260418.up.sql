-- Enable pgvector extension if not already enabled
CREATE EXTENSION IF NOT EXISTS vector;

-- Drop old table if exists
DROP TABLE IF EXISTS knowledge_base;

-- Create new knowledge_chunks table
CREATE TABLE knowledge_chunks (
    id SERIAL PRIMARY KEY,
    source TEXT NOT NULL, -- File name or Google Drive file ID
    content TEXT NOT NULL,
    embedding vector(768), -- Assuming 768 dimensions for text-embedding-005
    language TEXT, -- e.g., 'both', 'en', 'id'
    tags TEXT[] -- Array of tags
);

-- Create index for vector similarity search
CREATE INDEX ON knowledge_chunks USING ivfflat (embedding vector_cosine_ops);