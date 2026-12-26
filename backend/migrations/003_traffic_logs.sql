CREATE TABLE IF NOT EXISTS traffic_logs (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  user_id VARCHAR(36) NULL,
  ip_address VARCHAR(45) NOT NULL,
  method VARCHAR(10) NOT NULL,
  path VARCHAR(255) NOT NULL,
  status_code SMALLINT UNSIGNED NOT NULL,
  duration_ms INT UNSIGNED NOT NULL DEFAULT 0,
  is_rate_limited TINYINT(1) NOT NULL DEFAULT 0,
  user_agent VARCHAR(255) NOT NULL DEFAULT '',
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  KEY idx_traffic_created (created_at),
  KEY idx_traffic_ip_created (ip_address, created_at),
  KEY idx_traffic_user_created (user_id, created_at),
  KEY idx_traffic_status_created (status_code, created_at),
  KEY idx_traffic_ratelimit_created (is_rate_limited, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
