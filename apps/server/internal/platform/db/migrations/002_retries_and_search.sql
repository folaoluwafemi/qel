-- Retryable ingestion: transient failures back off instead of dying on the first error.
ALTER TABLE vault_objects ADD COLUMN IF NOT EXISTS attempts INT NOT NULL DEFAULT 0;
ALTER TABLE vault_objects ADD COLUMN IF NOT EXISTS next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT NOW();

-- Postgres rejects tsvectors over 1 MB, which made long transcripts and PDFs impossible to
-- save. Index a bounded prefix; the full text is still stored.
DROP INDEX IF EXISTS idx_vault_objects_search;
ALTER TABLE vault_objects DROP COLUMN IF EXISTS search_vector;
ALTER TABLE vault_objects ADD COLUMN search_vector tsvector GENERATED ALWAYS AS (
    setweight(to_tsvector('english', left(title, 1000)), 'A') ||
    setweight(to_tsvector('english', left(raw_text, 100000)), 'B') ||
    setweight(to_tsvector('english', left(extracted_text, 100000)), 'C')
) STORED;
CREATE INDEX idx_vault_objects_search ON vault_objects USING GIN (search_vector);
