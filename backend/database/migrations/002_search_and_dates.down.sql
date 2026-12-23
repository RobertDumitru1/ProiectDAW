DROP INDEX IF EXISTS idx_study_groups_subject_search;
DROP INDEX IF EXISTS idx_posts_created_at;
DROP INDEX IF EXISTS idx_posts_subject_search;
DROP INDEX IF EXISTS idx_posts_author_id;
DROP INDEX IF EXISTS idx_users_faculty_search;
DROP INDEX IF EXISTS idx_users_name_search;

ALTER TABLE study_groups DROP COLUMN subject_search;
ALTER TABLE study_groups DROP COLUMN name_search;
ALTER TABLE study_groups DROP COLUMN updated_at;

ALTER TABLE posts DROP COLUMN subject_search;
ALTER TABLE posts DROP COLUMN title_search;
ALTER TABLE posts DROP COLUMN updated_at;

ALTER TABLE users DROP COLUMN faculty_search;
