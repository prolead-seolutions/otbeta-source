package domain

import "time"

// QueryType enumerates AHIMA/ACDIS compliant query formats.
type QueryType string

const (
	QueryTypeOpenEnded      QueryType = "open_ended"
	QueryTypeMultipleChoice QueryType = "multiple_choice"
	QueryTypeYesNo          QueryType = "yes_no"
)

// QueryStatus tracks human-in-the-loop governance over generated queries.
type QueryStatus string

const (
	QueryStatusPendingCDIReview QueryStatus = "pending_cdi_review"
	QueryStatusComplianceBlocked QueryStatus = "compliance_blocked"
	QueryStatusApproved         QueryStatus = "approved"
	QueryStatusSentToProvider   QueryStatus = "sent_to_provider"
	QueryStatusAnswered         QueryStatus = "answered"
	QueryStatusSuppressed       QueryStatus = "suppressed"
	QueryStatusCancelled        QueryStatus = "cancelled"
)

// FirewallDecision is the deterministic Compliance Firewall verdict.
type FirewallDecision string

const (
	FirewallPass         FirewallDecision = "PASS"
	FirewallBlock        FirewallDecision = "BLOCK"
	FirewallManualReview FirewallDecision = "MANUAL_REVIEW"
)

// QueryOption represents a permitted provider response option with chart provenance.
type QueryOption struct {
	Label            string `json:"label"`
	EvidenceCitation string `json:"evidenceCitation,omitempty"`
	IsEscapeOption   bool   `json:"isEscapeOption"` // True for "Other" or "Clinically unable to determine"
}

// ComplianceViolation records why the Compliance Firewall blocked or flagged a query.
type ComplianceViolation struct {
	Code            string `json:"code"`
	Severity        string `json:"severity"` // block, warning
	RuleReference   string `json:"ruleReference"`
	Message         string `json:"message"`
	MatchedFragment string `json:"matchedFragment,omitempty"`
}

// ComplianceCheckResult is the immutable output of the AHIMA/ACDIS Compliance Firewall.
type ComplianceCheckResult struct {
	Passed           bool                  `json:"passed"`
	FirewallDecision FirewallDecision      `json:"firewallDecision"`
	Violations       []ComplianceViolation `json:"violations"`
	CheckedAt        time.Time             `json:"checkedAt"`
}

// PhysicianQuery models Section 14 Physician Query Management + Governance metadata.
type PhysicianQuery struct {
	ID                        string                `json:"id"`
	OwnerUserID               string                `json:"ownerUserId,omitempty"`
	AuditID                   string                `json:"auditId"`
	RuleID                   string                `json:"ruleId"`
	ClinicalFamily           string                `json:"clinicalFamily"`
	RuleVersion              string                `json:"ruleVersion"`
	GuidelineSource          string                `json:"guidelineSource"`
	DocumentationIssue       string                `json:"documentationIssue"`
	ClinicalEvidenceAndSource string               `json:"clinicalEvidenceAndSource"`
	NonleadingQueryText      string                `json:"nonleadingQueryText"`
	QueryType                QueryType             `json:"queryType"`
	Options                  []QueryOption         `json:"options"`
	Status                   QueryStatus           `json:"status"`
	ComplianceResult         ComplianceCheckResult `json:"complianceResult"`
	CDIReviewer              string                `json:"cdiReviewer,omitempty"`
	CDIReviewNotes           string                `json:"cdiReviewNotes,omitempty"`
	ProviderResponse         string                `json:"providerResponse,omitempty"`
	ProviderResponseAt       *time.Time            `json:"providerResponseAt,omitempty"`
	CreatedAt                time.Time             `json:"createdAt"`
	UpdatedAt                time.Time             `json:"updatedAt"`
}

// QueryAuditEvent records an immutable audit trail entry for RAC/payer defensibility.
type QueryAuditEvent struct {
	ID                string           `json:"id"`
	QueryID           string           `json:"queryId"`
	AuditID           string           `json:"auditId"`
	EventType         string           `json:"eventType"` // CREATED, FIREWALL_CHECKED, CDI_EDITED, APPROVED, SENT_TO_PROVIDER, SUPPRESSED, CANCELLED, PROVIDER_RESPONDED
	Actor             string           `json:"actor"`
	ActorRole         string           `json:"actorRole"`
	PreviousStatus    QueryStatus      `json:"previousStatus,omitempty"`
	NewStatus         QueryStatus      `json:"newStatus"`
	Notes             string           `json:"notes,omitempty"`
	QueryTextSnapshot string           `json:"queryTextSnapshot"`
	FirewallDecision  FirewallDecision `json:"firewallDecision"`
	ViolationCount    int              `json:"violationCount"`
	CreatedAt         time.Time        `json:"createdAt"`
}
