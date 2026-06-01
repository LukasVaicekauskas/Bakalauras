-- PostgreSQL: users, sessions, family trees; genealogy rows scoped via people.tree_id.

CREATE TABLE IF NOT EXISTS users (
  id TEXT PRIMARY KEY,
  username TEXT NOT NULL UNIQUE,
  password_hash TEXT NOT NULL,
  created_at TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS sessions (
  token TEXT PRIMARY KEY,
  user_id TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  expires_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS ix_sessions_user ON sessions (user_id);

CREATE TABLE IF NOT EXISTS family_trees (
  id TEXT PRIMARY KEY,
  user_id TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  name TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS ix_family_trees_user ON family_trees (user_id);

CREATE TABLE IF NOT EXISTS people (
  id TEXT PRIMARY KEY,
  tree_id TEXT NOT NULL REFERENCES family_trees (id) ON DELETE CASCADE,
  given_name TEXT NOT NULL DEFAULT '',
  family_name TEXT NOT NULL DEFAULT '',
  gender INTEGER NOT NULL DEFAULT 0,
  birth_date TEXT,
  death_date TEXT,
  notes TEXT NOT NULL DEFAULT '',
  photo_path TEXT NOT NULL DEFAULT ''
);

CREATE UNIQUE INDEX IF NOT EXISTS ix_people_unique_tree
  ON people (tree_id, given_name, family_name, birth_date);

CREATE INDEX IF NOT EXISTS ix_people_tree ON people (tree_id);

CREATE TABLE IF NOT EXISTS relationships (
  id TEXT PRIMARY KEY,
  source_person_id TEXT NOT NULL REFERENCES people (id) ON DELETE CASCADE,
  target_person_id TEXT NOT NULL REFERENCES people (id) ON DELETE CASCADE,
  type INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS ix_relationships_source ON relationships (source_person_id);
CREATE INDEX IF NOT EXISTS ix_relationships_target ON relationships (target_person_id);

CREATE TABLE IF NOT EXISTS attachments (
  id TEXT PRIMARY KEY,
  person_id TEXT NOT NULL REFERENCES people (id) ON DELETE CASCADE,
  original_name TEXT NOT NULL DEFAULT '',
  stored_relative_path TEXT NOT NULL,
  mime_type TEXT NOT NULL DEFAULT '',
  description TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS ix_attachments_person ON attachments (person_id);

CREATE TABLE IF NOT EXISTS events (
  id TEXT PRIMARY KEY,
  person_id TEXT NOT NULL REFERENCES people (id) ON DELETE CASCADE,
  event_type TEXT NOT NULL DEFAULT '',
  date_text TEXT NOT NULL DEFAULT '',
  place TEXT NOT NULL DEFAULT '',
  notes TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS ix_events_person ON events (person_id);
