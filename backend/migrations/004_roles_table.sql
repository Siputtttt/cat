-- Normalized roles table (single source of truth for user roles).
-- Backend startup also migrates existing users.role ENUM values to users.role_id via db.EnsureRolesSchema.
CREATE TABLE IF NOT EXISTS roles (
  id TINYINT UNSIGNED NOT NULL PRIMARY KEY,
  code VARCHAR(32) NOT NULL,
  name VARCHAR(64) NOT NULL,
  description VARCHAR(255) NOT NULL DEFAULT '',
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  UNIQUE KEY uq_roles_code (code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

INSERT INTO roles (id, code, name, description) VALUES
  (1, 'superadmin', 'Super Admin', 'Akses penuh termasuk monitoring trafik, keamanan, pengguna, bank soal, dan pengaturan SKD.'),
  (2, 'admin', 'Admin', 'Fokus mengelola bank soal TWK, TIU, dan TKP.'),
  (3, 'user', 'User', 'Peserta latihan dan tryout SKD.')
ON DUPLICATE KEY UPDATE
  code = VALUES(code),
  name = VALUES(name),
  description = VALUES(description);
