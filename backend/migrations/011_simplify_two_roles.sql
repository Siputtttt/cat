-- Simplifies user roles from 3 (superadmin, admin, user) to 2 (superadmin, user).
-- Backend startup applies this transition idempotently via db.EnsureRolesSchema.
-- Legacy 'admin' accounts are reassigned to 'user' (least privilege).
UPDATE users u
JOIN roles r_admin ON r_admin.id = u.role_id AND r_admin.code = 'admin'
JOIN roles r_user ON r_user.code = 'user'
SET u.role_id = r_user.id;

DELETE FROM roles WHERE code = 'admin';

UPDATE roles SET id = 2 WHERE id = 3 AND code = 'user';

ALTER TABLE users
  MODIFY COLUMN role_id TINYINT UNSIGNED NOT NULL DEFAULT 2;
