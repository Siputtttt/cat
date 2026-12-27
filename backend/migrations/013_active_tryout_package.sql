-- Opsi A: Pin one active Bank Soal package for Tryout SKD in skd_configs
-- and record which package each exam session used for per-package leaderboard separation.

ALTER TABLE skd_configs
  ADD COLUMN active_package_id VARCHAR(36) NULL AFTER tkp_pg,
  ADD CONSTRAINT fk_skd_configs_active_package
    FOREIGN KEY (active_package_id) REFERENCES question_packages (id)
    ON UPDATE CASCADE ON DELETE SET NULL;

ALTER TABLE exam_sessions
  ADD COLUMN package_id VARCHAR(36) NULL AFTER config_code,
  ADD KEY idx_exam_sessions_package_lb (mode, package_id, status, passed, total_score, finished_at),
  ADD CONSTRAINT fk_exam_sessions_package
    FOREIGN KEY (package_id) REFERENCES question_packages (id)
    ON UPDATE CASCADE ON DELETE SET NULL;
