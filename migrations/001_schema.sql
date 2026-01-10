-- Manty DLP SaaS Multi-Tenancy Schema
-- Database: manty_dlp (set DB_NAME environment variable to override)

-- 데이터베이스 생성
CREATE DATABASE IF NOT EXISTS manty_dlp
    DEFAULT CHARACTER SET utf8mb4
    DEFAULT COLLATE utf8mb4_unicode_ci;

USE manty_dlp;

-- 테넌트 테이블
CREATE TABLE IF NOT EXISTS tenants (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    uuid VARCHAR(36) NOT NULL UNIQUE,
    name VARCHAR(255) NOT NULL,
    api_key VARCHAR(128) NOT NULL UNIQUE,
    api_key_hash VARCHAR(128) NOT NULL,
    status ENUM('active', 'suspended', 'deleted') DEFAULT 'active',
    plan ENUM('free', 'standard', 'enterprise') DEFAULT 'standard',
    daily_scan_limit INT DEFAULT 10000,
    monthly_scan_limit INT DEFAULT 300000,
    max_custom_rules INT DEFAULT 50,
    contact_email VARCHAR(255),
    webhook_url VARCHAR(512),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    INDEX idx_api_key (api_key),
    INDEX idx_status (status),
    INDEX idx_uuid (uuid)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 시스템 기본 룰 테이블
CREATE TABLE IF NOT EXISTS system_rules (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    rule_code VARCHAR(50) NOT NULL UNIQUE,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    category ENUM('korean', 'global', 'financial') NOT NULL,
    pattern_regex TEXT,
    has_validator BOOLEAN DEFAULT FALSE,
    default_confidence DECIMAL(3,2) DEFAULT 0.85,
    is_active BOOLEAN DEFAULT TRUE,
    display_order INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_rule_code (rule_code),
    INDEX idx_category (category)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 테넌트별 룰 설정 테이블
CREATE TABLE IF NOT EXISTS tenant_rule_settings (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    tenant_id BIGINT UNSIGNED NOT NULL,
    system_rule_id BIGINT UNSIGNED NOT NULL,
    is_enabled BOOLEAN DEFAULT TRUE,
    confidence_threshold DECIMAL(3,2) DEFAULT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_tenant_rule (tenant_id, system_rule_id),
    FOREIGN KEY (tenant_id) REFERENCES tenants(id) ON DELETE CASCADE,
    FOREIGN KEY (system_rule_id) REFERENCES system_rules(id) ON DELETE CASCADE,
    INDEX idx_tenant_id (tenant_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 커스텀 룰 테이블
CREATE TABLE IF NOT EXISTS custom_rules (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    tenant_id BIGINT UNSIGNED NOT NULL,
    rule_code VARCHAR(50) NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    pattern_regex TEXT NOT NULL,
    pattern_flags VARCHAR(20) DEFAULT '',
    confidence DECIMAL(3,2) DEFAULT 0.80,
    priority INT DEFAULT 100,
    mask_pattern VARCHAR(255) DEFAULT '****',
    mask_char CHAR(1) DEFAULT '*',
    mask_start INT DEFAULT 0,
    mask_end INT DEFAULT -1,
    is_enabled BOOLEAN DEFAULT TRUE,
    is_validated BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_tenant_rule_code (tenant_id, rule_code),
    FOREIGN KEY (tenant_id) REFERENCES tenants(id) ON DELETE CASCADE,
    INDEX idx_tenant_enabled (tenant_id, is_enabled)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- API 사용량 추적 테이블
CREATE TABLE IF NOT EXISTS api_usage (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    tenant_id BIGINT UNSIGNED NOT NULL,
    date DATE NOT NULL,
    scan_count INT DEFAULT 0,
    detected_count INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_tenant_date (tenant_id, date),
    FOREIGN KEY (tenant_id) REFERENCES tenants(id) ON DELETE CASCADE,
    INDEX idx_date (date)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 시스템 기본 룰 데이터 삽입
INSERT INTO system_rules (rule_code, name, description, category, has_validator, default_confidence, display_order) VALUES
-- Korean PII
('KOREAN_RRN', '주민등록번호', '한국 주민등록번호 (YYMMDD-GNNNNNN)', 'korean', TRUE, 0.95, 1),
('KOREAN_FOREIGNER_REG', '외국인등록번호', '외국인등록번호', 'korean', TRUE, 0.95, 2),
('KOREAN_DRIVER_LICENSE', '운전면허번호', '한국 운전면허번호 (XX-XX-XXXXXX-XX)', 'korean', TRUE, 0.90, 3),
('KOREAN_PASSPORT', '여권번호', '한국 여권번호', 'korean', TRUE, 0.85, 4),
('KOREAN_PHONE', '휴대폰번호', '한국 휴대폰번호 (010-XXXX-XXXX)', 'korean', FALSE, 0.85, 5),
('KOREAN_HEALTH_INSUR', '건강보험번호', '건강보험번호 (14자리)', 'korean', FALSE, 0.70, 6),
('KOREAN_BIZ_REG', '사업자등록번호', '사업자등록번호 (XXX-XX-XXXXX)', 'korean', TRUE, 0.90, 7),
-- Financial
('BANK_ACCOUNT', '계좌번호', '은행 계좌번호 (10-14자리)', 'financial', FALSE, 0.70, 8),
('CREDIT_CARD', '신용카드번호', '신용카드번호 (Visa, Mastercard, Amex 등)', 'financial', TRUE, 0.95, 9),
-- Global PII
('US_SSN', '미국 사회보장번호', 'US Social Security Number', 'global', TRUE, 0.90, 10),
('EMAIL', '이메일', '이메일 주소', 'global', FALSE, 0.95, 11),
('IPV4', 'IPv4 주소', 'IPv4 주소', 'global', FALSE, 0.70, 12),
('IPV6', 'IPv6 주소', 'IPv6 주소', 'global', FALSE, 0.70, 13),
('IBAN', 'IBAN', '국제은행계좌번호', 'global', TRUE, 0.95, 14)
ON DUPLICATE KEY UPDATE name=VALUES(name);
