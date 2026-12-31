-- Muse Studio — initial schema

CREATE TABLE IF NOT EXISTS accounts (
  id                    TEXT PRIMARY KEY,
  name                  TEXT NOT NULL,
  email                 TEXT,
  tier                  TEXT,

  access_token_enc      TEXT NOT NULL,
  api_key_enc           TEXT,
  auth_method           TEXT NOT NULL,

  proxy_id              TEXT REFERENCES proxies(id),

  quota_window_pct      INTEGER,
  quota_window_resets_at INTEGER,
  quota_weekly_pct      INTEGER,
  quota_weekly_resets_at INTEGER,
  quota_checked_at      INTEGER,

  is_active             INTEGER NOT NULL DEFAULT 0,
  last_used_at          INTEGER,
  created_at            INTEGER NOT NULL,
  updated_at            INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_accounts_active ON accounts(is_active);
CREATE INDEX IF NOT EXISTS idx_accounts_checked ON accounts(quota_checked_at);

CREATE TABLE IF NOT EXISTS proxies (
  id                    TEXT PRIMARY KEY,
  name                  TEXT NOT NULL,
  host                  TEXT NOT NULL,
  port                  INTEGER NOT NULL,
  username              TEXT,
  password_enc          TEXT,
  region                TEXT,

  is_active             INTEGER NOT NULL DEFAULT 1,
  last_check_at         INTEGER,
  latency_ms            INTEGER,
  consecutive_failures  INTEGER NOT NULL DEFAULT 0,

  created_at            INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_proxies_active ON proxies(is_active);

CREATE TABLE IF NOT EXISTS prompts (
  id                    TEXT PRIMARY KEY,
  title                 TEXT NOT NULL,
  body                  TEXT NOT NULL,
  category              TEXT NOT NULL,
  source                TEXT NOT NULL,
  variables             TEXT,

  usage_count           INTEGER NOT NULL DEFAULT 0,
  avg_rating            REAL,
  last_used_at          INTEGER,

  created_at            INTEGER NOT NULL,
  updated_at            INTEGER
);

CREATE INDEX IF NOT EXISTS idx_prompts_category ON prompts(category);
CREATE INDEX IF NOT EXISTS idx_prompts_source ON prompts(source);

CREATE TABLE IF NOT EXISTS projects (
  id                    TEXT PRIMARY KEY,
  name                  TEXT NOT NULL,
  description           TEXT,
  account_id            TEXT REFERENCES accounts(id),
  prompt_id             TEXT REFERENCES prompts(id),
  status                TEXT NOT NULL DEFAULT 'drafting',
  created_at            INTEGER NOT NULL,
  updated_at            INTEGER
);

CREATE INDEX IF NOT EXISTS idx_projects_status ON projects(status);

CREATE TABLE IF NOT EXISTS assets (
  id                    TEXT PRIMARY KEY,
  project_id            TEXT REFERENCES projects(id),
  account_id            TEXT REFERENCES accounts(id),
  prompt_id             TEXT REFERENCES prompts(id),

  type                  TEXT NOT NULL,
  filename              TEXT NOT NULL,
  mime                  TEXT NOT NULL,
  size_bytes            INTEGER NOT NULL,
  storage_path          TEXT NOT NULL,
  thumbnail_path        TEXT,

  rating                INTEGER,
  posted_at             INTEGER,
  posted_url            TEXT,

  created_at            INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_assets_project ON assets(project_id);
CREATE INDEX IF NOT EXISTS idx_assets_type ON assets(type);
