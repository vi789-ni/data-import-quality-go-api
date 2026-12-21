CREATE TABLE IF NOT EXISTS import_jobs (
 id BIGSERIAL PRIMARY KEY,
 file_name VARCHAR(255) NOT NULL,
 status VARCHAR(30) NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','processing','completed','failed')),
 total_records INTEGER NOT NULL DEFAULT 0 CHECK(total_records >= 0),
 valid_records INTEGER NOT NULL DEFAULT 0 CHECK(valid_records >= 0),
 invalid_records INTEGER NOT NULL DEFAULT 0 CHECK(invalid_records >= 0),
 created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE TABLE IF NOT EXISTS data_records (
 id BIGSERIAL PRIMARY KEY,
 import_job_id BIGINT NOT NULL REFERENCES import_jobs(id) ON DELETE CASCADE,
 external_id VARCHAR(120),
 customer_name VARCHAR(255),
 email VARCHAR(255),
 amount NUMERIC(14,2),
 record_status VARCHAR(20) NOT NULL CHECK(record_status IN ('valid','invalid')),
 validation_errors TEXT[] NOT NULL DEFAULT '{}',
 created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_records_job ON data_records(import_job_id);
