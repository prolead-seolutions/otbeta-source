package gormpersistence

import "time"

// AuditModel stores a CDIAudit aggregate in GORM with indexed lookup keys and JSON payloads.
type AuditModel struct {
	ID                     string `gorm:"primaryKey;size:64"`
	OwnerUserID            string `gorm:"index;size:64"`
	PatientMRN             string `gorm:"index;size:64"`
	EncounterID            string `gorm:"index;size:64"`
	Status                 string `gorm:"index;size:32"`
	DemographicsJSON       string `gorm:"type:text"`
	AuditInfoJSON          string `gorm:"type:text"`
	EmergencyDeptJSON      string `gorm:"type:text"`
	HistoryPhysicalJSON    string `gorm:"type:text"`
	DiagnosesJSON          string `gorm:"type:text"`
	LaboratoryJSON         string `gorm:"type:text"`
	PhysicianDocsJSON      string `gorm:"type:text"`
	MedicationsJSON        string `gorm:"type:text"`
	SurgeryProceduresJSON  string `gorm:"type:text"`
	RadiologyJSON          string `gorm:"type:text"`
	CardiacRespJSON        string `gorm:"type:text"`
	InterdisciplinaryJSON  string `gorm:"type:text"`
	ClinicalValidationJSON string `gorm:"type:text"`
	CodingAuditJSON        string `gorm:"type:text"`
	CreatedAt              time.Time
	UpdatedAt              time.Time
}

func (AuditModel) TableName() string { return "cdi_audits" }

// RuleModel stores a version-controlled CDI rule in GORM.
type RuleModel struct {
	ID                       string `gorm:"primaryKey;size:64"`
	RuleID                   string `gorm:"uniqueIndex;size:80"`
	RuleName                 string `gorm:"size:200"`
	RuleLayer                string `gorm:"index;size:40"`
	ClinicalCategory         string `gorm:"index;size:100"`
	ClinicalFamily           string `gorm:"index;size:80"`
	TriggerInEvidenceOnly    bool
	TriggerKeywordsJSON      string `gorm:"type:text"`
	RequiredIndicatorsJSON   string `gorm:"type:text"`
	SupportingIndicatorsJSON string `gorm:"type:text"`
	ContradictoryJSON        string `gorm:"type:text"`
	DocRequiredJSON          string `gorm:"type:text"`
	ExclusionCriteriaJSON    string `gorm:"type:text"`
	QueryThreshold           int
	GapType                  string `gorm:"size:64"`
	QueryType                string `gorm:"size:32"`
	AllowedResponsesJSON     string `gorm:"type:text"`
	ProhibitedResponsesJSON  string `gorm:"type:text"`
	QueryTemplate            string `gorm:"type:text"`
	HumanReviewRequired      bool
	Priority                 string `gorm:"size:32"`
	RuleVersion              string `gorm:"size:32"`
	GuidelineSource          string `gorm:"size:200"`
	EffectiveDate            string `gorm:"size:32"`
	Active                   bool   `gorm:"index"`
	CreatedAt                time.Time
	UpdatedAt                time.Time
}

func (RuleModel) TableName() string { return "cdi_rules" }

// PhysicianQueryModel stores generated or manual CDI physician queries in GORM.
type PhysicianQueryModel struct {
	ID                       string     `gorm:"primaryKey;size:64"`
	OwnerUserID              string     `gorm:"index;size:64"`
	AuditID                  string     `gorm:"index;size:64"`
	RuleID                   string     `gorm:"index;size:80"`
	ClinicalFamily           string     `gorm:"index;size:80"`
	RuleVersion              string     `gorm:"size:32"`
	GuidelineSource          string     `gorm:"size:200"`
	DocumentationIssue       string     `gorm:"type:text"`
	ClinicalEvidenceSource   string     `gorm:"type:text"`
	NonleadingQueryText      string     `gorm:"type:text"`
	QueryType                string     `gorm:"size:32"`
	OptionsJSON              string     `gorm:"type:text"`
	Status                   string     `gorm:"index;size:40"`
	ComplianceResultJSON     string     `gorm:"type:text"`
	CDIReviewer              string     `gorm:"size:120"`
	CDIReviewNotes           string     `gorm:"type:text"`
	ProviderResponse         string     `gorm:"type:text"`
	ProviderResponseAt       *time.Time
	CreatedAt                time.Time
	UpdatedAt                time.Time
}

func (PhysicianQueryModel) TableName() string { return "cdi_physician_queries" }

// GuidelineModel stores FY 2027 ICD-10-CM guideline reference records in GORM.
type GuidelineModel struct {
	ID              string `gorm:"primaryKey;size:64"`
	SectionCode     string `gorm:"uniqueIndex;size:64"`
	Title           string `gorm:"size:255"`
	FiscalYear      string `gorm:"size:16"`
	EffectivePeriod string `gorm:"size:64"`
	PageRange       string `gorm:"size:32"`
	Summary         string `gorm:"type:text"`
	KeyRulesJSON    string `gorm:"type:text"`
	CDITriggersJSON string `gorm:"type:text"`
}

func (GuidelineModel) TableName() string { return "cdi_guidelines" }

// QueryAuditEventModel persists an immutable compliance and review trail for RAC/payer defense.
type QueryAuditEventModel struct {
	ID                string    `gorm:"primaryKey;size:64"`
	QueryID           string    `gorm:"index;size:64"`
	AuditID           string    `gorm:"index;size:64"`
	EventType         string    `gorm:"index;size:64"`
	Actor             string    `gorm:"size:120"`
	ActorRole         string    `gorm:"size:64"`
	PreviousStatus    string    `gorm:"size:40"`
	NewStatus         string    `gorm:"size:40"`
	Notes             string    `gorm:"type:text"`
	QueryTextSnapshot string    `gorm:"type:text"`
	FirewallDecision  string    `gorm:"size:32"`
	ViolationCount    int
	CreatedAt         time.Time `gorm:"index"`
}

func (QueryAuditEventModel) TableName() string { return "cdi_query_audit_events" }

// PHIAccessLogModel persists HIPAA-style access audit events.
type PHIAccessLogModel struct {
	ID           string    `gorm:"primaryKey;size:64"`
	Method       string    `gorm:"size:16"`
	Path         string    `gorm:"index;size:255"`
	Actor        string    `gorm:"index;size:120"`
	ActorRole    string    `gorm:"size:64"`
	ResourceType string    `gorm:"size:64"`
	ResourceID   string    `gorm:"size:64"`
	StatusCode   int
	AccessedAt   time.Time `gorm:"index"`
}

func (PHIAccessLogModel) TableName() string { return "cdi_phi_access_logs" }

// UserModel persists CDI platform user accounts and superusers.
type UserModel struct {
	ID           string    `gorm:"primaryKey;size:64"`
	Username     string    `gorm:"uniqueIndex;size:80"`
	Email        string    `gorm:"uniqueIndex;size:160"`
	FullName     string    `gorm:"size:160"`
	Role         string    `gorm:"index;size:40"`
	PasswordHash      string    `gorm:"size:255"`
	TOTPSecret        string    `gorm:"size:255"`
	TOTPEnabled       bool      `gorm:"index"`
	RecoveryCodesJSON string    `gorm:"type:text"`
	IsSuperuser       bool      `gorm:"index"`
	Active       bool      `gorm:"index"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (UserModel) TableName() string { return "cdi_users" }

// RevokedTokenModel persists revoked JWT JTIs across multi-instance backend workers.
type RevokedTokenModel struct {
	JTI       string    `gorm:"primaryKey;size:128"`
	ExpiresAt time.Time `gorm:"index"`
}

func (RevokedTokenModel) TableName() string { return "cdi_revoked_tokens" }
