-- Tenant name unique 제약조건 추가
ALTER TABLE tenants ADD UNIQUE KEY idx_name (name);
