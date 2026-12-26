-- Configures users.role with three supported roles: superadmin, admin, and user.
-- Backend startup also applies this transition idempotently via db.EnsureUserRoleColumn.
ALTER TABLE users
  MODIFY COLUMN role ENUM('superadmin', 'admin', 'user') NOT NULL DEFAULT 'user';
