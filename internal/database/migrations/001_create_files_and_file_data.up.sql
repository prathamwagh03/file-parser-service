CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TYPE file_processing_status AS ENUM ('NEW', 'IN_PROGRESS', 'COMPLETED', 'FAILED');

CREATE TABLE files (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    file_name TEXT NOT NULL,
    processing_status file_processing_status NOT NULL DEFAULT 'NEW',
    progress INTEGER NOT NULL DEFAULT 0 CHECK (progress BETWEEN 0 AND 100),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE TABLE file_data (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    file_id UUID NOT NULL REFERENCES files(id) ON DELETE CASCADE,
    file_data JSONB DEFAULT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX file_data_file_id_idx ON file_data (file_id) WHERE deleted_at IS NULL;
CREATE INDEX files_created_at_idx ON files (created_at DESC) WHERE deleted_at IS NULL;
