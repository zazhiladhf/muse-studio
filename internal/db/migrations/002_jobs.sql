-- Muse Studio — jobs table (Fase 4: batch pipeline)
-- Dibuat sekarang supaya migration baru tidak diperlukan saat Pipeline aktif.

CREATE TABLE IF NOT EXISTS jobs (
  id                    TEXT PRIMARY KEY,
  project_id            TEXT REFERENCES projects(id),
  account_id            TEXT REFERENCES accounts(id),
  prompt_id             TEXT REFERENCES prompts(id),

  type                  TEXT NOT NULL,
  status                TEXT NOT NULL DEFAULT 'pending',
  error                 TEXT,
  result_path           TEXT,

  started_at            INTEGER,
  finished_at           INTEGER,
  created_at            INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_jobs_status ON jobs(status);
CREATE INDEX IF NOT EXISTS idx_jobs_project ON jobs(project_id);
