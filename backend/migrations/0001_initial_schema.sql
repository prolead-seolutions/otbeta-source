-- OT Beta Initial Schema Migration (PostgreSQL / SQLite compatible)
-- Mirrors backend/internal/infrastructure/persistence/gorm/models.go

CREATE TABLE IF NOT EXISTS cdi_audits (
    id VARCHAR(64) PRIMARY KEY,
    patient_mrn VARCHAR(64),
    encounter_id VARCHAR(64),
    status VARCHAR(32),
    demographics_json TEXT,
    audit_info_json TEXT,
    emergency_dept_json TEXT,
    history_physical_json TEXT,
    diagnoses_json TEXT,
    laboratory_json TEXT,
    physician_docs_json TEXT,
    medications_json TEXT,
    surgery_procedures_json TEXT,
    radiology_json TEXT,
    cardiac_resp_json TEXT,
    interdisciplinary_json TEXT,
    clinical_validation_json TEXT,
    coding_audit_json TEXT,
    created_at TIMESTAMP,
    updated_at TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_cdi_audits_mrn ON cdi_audits (patient_mrn);
CREATE INDEX IF NOT EXISTS idx_cdi_audits_encounter ON cdi_audits (encounter_id);
CREATE INDEX IF NOT EXISTS idx_cdi_audits_status ON cdi_audits (status);

CREATE TABLE IF NOT EXISTS cdi_rules (
    id VARCHAR(64) PRIMARY KEY,
    rule_id VARCHAR(80) UNIQUE NOT NULL,
    rule_name VARCHAR(200),
    rule_layer VARCHAR(40),
    clinical_category VARCHAR(100),
    clinical_family VARCHAR(80),
    trigger_in_evidence_only BOOLEAN,
    trigger_keywords_json TEXT,
    required_indicators_json TEXT,
    supporting_indicators_json TEXT,
    contradictory_json TEXT,
    doc_required_json TEXT,
    exclusion_criteria_json TEXT,
    query_threshold INTEGER,
    gap_type VARCHAR(64),
    query_type VARCHAR(32),
    allowed_responses_json TEXT,
    prohibited_responses_json TEXT,
    query_template TEXT,
    human_review_required BOOLEAN,
    priority VARCHAR(32),
    rule_version VARCHAR(32),
    guideline_source VARCHAR(200),
    effective_date VARCHAR(32),
    active BOOLEAN,
    created_at TIMESTAMP,
    updated_at TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_cdi_rules_layer ON cdi_rules (rule_layer);
CREATE INDEX IF NOT EXISTS idx_cdi_rules_active ON cdi_rules (active);

CREATE TABLE IF NOT EXISTS cdi_physician_queries (
    id VARCHAR(64) PRIMARY KEY,
    audit_id VARCHAR(64),
    rule_id VARCHAR(80),
    clinical_family VARCHAR(80),
    rule_version VARCHAR(32),
    guideline_source VARCHAR(200),
    documentation_issue TEXT,
    clinical_evidence_source TEXT,
    nonleading_query_text TEXT,
    query_type VARCHAR(32),
    options_json TEXT,
    status VARCHAR(40),
    compliance_result_json TEXT,
    cdi_reviewer VARCHAR(120),
    cdi_review_notes TEXT,
    provider_response TEXT,
    provider_response_at TIMESTAMP,
    created_at TIMESTAMP,
    updated_at TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_cdi_queries_audit ON cdi_physician_queries (audit_id);
CREATE INDEX IF NOT EXISTS idx_cdi_queries_status ON cdi_physician_queries (status);

CREATE TABLE IF NOT EXISTS cdi_guidelines (
    id VARCHAR(64) PRIMARY KEY,
    section_code VARCHAR(64) UNIQUE NOT NULL,
    title VARCHAR(255),
    fiscal_year VARCHAR(16),
    effective_period VARCHAR(64),
    page_range VARCHAR(32),
    summary TEXT,
    key_rules_json TEXT,
    cdi_triggers_json TEXT
);

CREATE TABLE IF NOT EXISTS cdi_query_audit_events (
    id VARCHAR(64) PRIMARY KEY,
    query_id VARCHAR(64),
    audit_id VARCHAR(64),
    event_type VARCHAR(64),
    actor VARCHAR(120),
    actor_role VARCHAR(64),
    previous_status VARCHAR(40),
    new_status VARCHAR(40),
    notes TEXT,
    query_text_snapshot TEXT,
    firewall_decision VARCHAR(32),
    violation_count INTEGER,
    created_at TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_cdi_qev_query ON cdi_query_audit_events (query_id);
CREATE INDEX IF NOT EXISTS idx_cdi_qev_audit ON cdi_query_audit_events (audit_id);

CREATE TABLE IF NOT EXISTS cdi_phi_access_logs (
    id VARCHAR(64) PRIMARY KEY,
    method VARCHAR(16),
    path VARCHAR(255),
    actor VARCHAR(120),
    actor_role VARCHAR(64),
    resource_type VARCHAR(64),
    resource_id VARCHAR(64),
    status_code INTEGER,
    accessed_at TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_cdi_phi_actor ON cdi_phi_access_logs (actor);
CREATE INDEX IF NOT EXISTS idx_cdi_phi_accessed_at ON cdi_phi_access_logs (accessed_at);

CREATE TABLE IF NOT EXISTS cdi_users (
    id VARCHAR(64) PRIMARY KEY,
    username VARCHAR(80) UNIQUE NOT NULL,
    email VARCHAR(160) UNIQUE NOT NULL,
    full_name VARCHAR(160),
    role VARCHAR(40),
    password_hash VARCHAR(255) NOT NULL,
    totp_secret VARCHAR(255),
    totp_enabled BOOLEAN DEFAULT FALSE,
    recovery_codes_json TEXT,
    is_superuser BOOLEAN DEFAULT FALSE,
    active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP,
    updated_at TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_cdi_users_role ON cdi_users (role);

CREATE TABLE IF NOT EXISTS cdi_revoked_tokens (
    jti VARCHAR(128) PRIMARY KEY,
    expires_at TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_cdi_revoked_exp ON cdi_revoked_tokens (expires_at);
