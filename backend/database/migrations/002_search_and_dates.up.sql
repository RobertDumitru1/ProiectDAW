ALTER TABLE users ADD COLUMN faculty_search TEXT NOT NULL DEFAULT '';

ALTER TABLE posts ADD COLUMN updated_at INTEGER NOT NULL DEFAULT 0;
ALTER TABLE posts ADD COLUMN title_search TEXT NOT NULL DEFAULT '';
ALTER TABLE posts ADD COLUMN subject_search TEXT NOT NULL DEFAULT '';

ALTER TABLE study_groups ADD COLUMN updated_at INTEGER NOT NULL DEFAULT 0;
ALTER TABLE study_groups ADD COLUMN name_search TEXT NOT NULL DEFAULT '';
ALTER TABLE study_groups ADD COLUMN subject_search TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_users_name_search ON users(name_search);
CREATE INDEX IF NOT EXISTS idx_users_faculty_search ON users(faculty_search);
CREATE INDEX IF NOT EXISTS idx_posts_author_id ON posts(author_id);
CREATE INDEX IF NOT EXISTS idx_posts_subject_search ON posts(subject_search);
CREATE INDEX IF NOT EXISTS idx_posts_created_at ON posts(created_at);
CREATE INDEX IF NOT EXISTS idx_study_groups_subject_search ON study_groups(subject_search);
