-- Track whether each user has completed the initial dashboard onboarding tutorial.

ALTER TABLE users
  ADD COLUMN onboarding_completed_at DATETIME(3) NULL AFTER password_hash;
