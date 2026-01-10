-- 검출 로그 테이블
CREATE TABLE IF NOT EXISTS detection_logs (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    tenant_id BIGINT UNSIGNED NOT NULL,
    scan_type ENUM('text', 'file') NOT NULL DEFAULT 'text',
    file_name VARCHAR(512) NULL,
    file_type VARCHAR(100) NULL,
    file_size BIGINT UNSIGNED NULL,
    total_findings INT UNSIGNED NOT NULL DEFAULT 0,
    findings_summary JSON NULL COMMENT '검출 요약 (rule_code, category, count)',
    findings_detail JSON NULL COMMENT '상세 검출 내역',
    client_ip VARCHAR(45) NULL,
    request_id VARCHAR(64) NULL,
    processing_time_ms INT UNSIGNED NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (tenant_id) REFERENCES tenants(id) ON DELETE CASCADE,
    INDEX idx_detection_logs_tenant_id (tenant_id),
    INDEX idx_detection_logs_created_at (created_at),
    INDEX idx_detection_logs_scan_type (scan_type),
    INDEX idx_detection_logs_tenant_created (tenant_id, created_at DESC)
);
