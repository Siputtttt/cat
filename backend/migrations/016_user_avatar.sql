-- Store optional profile avatar URL (e.g. from Google OAuth).

ALTER TABLE users
  ADD COLUMN avatar_url VARCHAR(512) NULL AFTER google_id;
