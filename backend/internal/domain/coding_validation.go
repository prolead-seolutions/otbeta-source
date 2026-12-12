package domain

import "time"

// CodingIssueSeverity classifies FY 2027 ICD-10-CM validation findings.
type CodingIssueSeverity string

const (
	CodingSeverityError   CodingIssueSeverity = "error"
	CodingSeverityWarning CodingIssueSeverity = "warning"
	CodingSeverityInfo    CodingIssueSeverity = "info"
)

// CodingValidationIssue captures a specific FY 2027 ICD-10-CM guideline or tabular conflict.
type CodingValidationIssue struct {
	Code             string              `json:"code"`
	Severity         CodingIssueSeverity `json:"severity"`
	GuidelineSection string              `json:"guidelineSection"`
	Message          string              `json:"message"`
	AffectedCodes    []string            `json:"affectedCodes,omitempty"`
}

// CodingValidationReport summarizes FY 2027 ICD-10-CM tabular, sequencing, and POA compliance.
type CodingValidationReport struct {
	AuditID           string                  `json:"auditId"`
	Valid             bool                    `json:"valid"`
	Issues            []CodingValidationIssue `json:"issues"`
	SuggestedLinkages []string                `json:"suggestedLinkages"`
	CheckedAt         time.Time               `json:"checkedAt"`
}

// PHIAccessLog captures HIPAA-style access audit events for PHI endpoints.
type PHIAccessLog struct {
	ID           string    `json:"id"`
	Method       string    `json:"method"`
	Path         string    `json:"path"`
	Actor        string    `json:"actor"`
	ActorRole    string    `json:"actorRole"`
	ResourceType string    `json:"resourceType"`
	ResourceID   string    `json:"resourceId,omitempty"`
	StatusCode   int       `json:"statusCode"`
	AccessedAt   time.Time `json:"accessedAt"`
}
