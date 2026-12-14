package domain

import "time"

// RuleLayer classifies a rule across the 4 backend layers defined in CDI_Algorythm_12_2_2026.
type RuleLayer string

const (
	RuleLayerUniversal       RuleLayer = "universal"
	RuleLayerDiseaseSpecific RuleLayer = "disease_specific"
	RuleLayerQueryGeneration RuleLayer = "query_generation"
	RuleLayerCompliance      RuleLayer = "compliance"
)

// GapType identifies the CDI documentation gap category.
type GapType string

const (
	GapMissingDiagnosis       GapType = "missing_diagnosis"
	GapSpecificity            GapType = "specificity"
	GapConflictingDoc         GapType = "conflicting_documentation"
	GapClinicalValidation     GapType = "clinical_validation"
	GapCausality              GapType = "causality"
	GapPOA                    GapType = "poa"
	GapComplications          GapType = "complications"
	GapProcedureClarification GapType = "procedure_clarification"
	GapActiveVsHistorical     GapType = "active_vs_historical"
)

// RuleOutcome captures the deterministic evaluation output for a single CDI rule.
type RuleOutcome string

const (
	OutcomeNoQuery         RuleOutcome = "NO_QUERY"
	OutcomeQueryCandidate  RuleOutcome = "QUERY_CANDIDATE"
	OutcomeManualReview    RuleOutcome = "CDI_MANUAL_REVIEW"
	OutcomeSuppressed      RuleOutcome = "SUPPRESSED"
)

// Priority ranks CDI opportunity urgency.
type Priority string

const (
	PriorityCritical Priority = "critical"
	PriorityHigh     Priority = "high"
	PriorityMedium   Priority = "medium"
	PriorityLow      Priority = "low"
)

// CDIRule represents a version-controlled machine-readable rule from CDI Automation Backend Spec v1.
type CDIRule struct {
	ID                      string    `json:"id"`
	RuleID                  string    `json:"ruleId"`
	RuleName                string    `json:"ruleName"`
	RuleLayer               RuleLayer `json:"ruleLayer"`
	ClinicalCategory        string    `json:"clinicalCategory"`
	ClinicalFamily          string    `json:"clinicalFamily"` // Condition family for consolidated duplicate suppression (e.g. "Sepsis", "Renal")
	TriggerKeywords         []string  `json:"triggerKeywords"`         // Terms in provider docs or clinical data that activate evaluation
	TriggerInEvidenceOnly   bool      `json:"triggerInEvidenceOnly"`   // True when rule fires from clinical evidence missing from provider dx
	RequiredIndicators      []string  `json:"requiredIndicators"`      // Clinical indicators needed to support query
	SupportingIndicators    []string  `json:"supportingIndicators"`    // Additional corroborating findings
	ContradictoryIndicators []string  `json:"contradictoryIndicators"` // Findings causing conflict -> CDI_MANUAL_REVIEW
	DocumentationRequired   []string  `json:"documentationRequired"`   // Terms/phrases showing documentation is ALREADY complete (NO_QUERY)
	ExclusionCriteria       []string  `json:"exclusionCriteria"`       // Conditions suppressing query generation
	QueryThreshold          int       `json:"queryThreshold"`          // Minimum required indicators count
	GapType                 GapType   `json:"gapType"`
	QueryType               QueryType `json:"queryType"`
	AllowedResponses        []string  `json:"allowedResponses"`
	ProhibitedResponses     []string  `json:"prohibitedResponses"`
	QueryTemplate           string    `json:"queryTemplate"`
	HumanReviewRequired     bool      `json:"humanReviewRequired"`
	Priority                Priority  `json:"priority"`
	RuleVersion             string    `json:"ruleVersion"`
	GuidelineSource         string    `json:"guidelineSource"`
	EffectiveDate           string    `json:"effectiveDate"`
	Active                  bool      `json:"active"`
}

// EvidenceMatch links a matched indicator back to its chart source.
type EvidenceMatch struct {
	Indicator string `json:"indicator"`
	Source    string `json:"source"`
	Excerpt   string `json:"excerpt"`
}

// RuleEvaluationResult holds the traceable output when a CDIRule runs on a chart.
type RuleEvaluationResult struct {
	RuleID                 string          `json:"ruleId"`
	RuleName               string          `json:"ruleName"`
	RuleVersion            string          `json:"ruleVersion"`
	GuidelineSource        string          `json:"guidelineSource"`
	ClinicalCategory       string          `json:"clinicalCategory"`
	ClinicalFamily         string          `json:"clinicalFamily"`
	GapType                GapType         `json:"gapType"`
	Priority               Priority        `json:"priority"`
	Outcome                RuleOutcome     `json:"outcome"`
	DocumentationGap       string          `json:"documentationGap"`
	SupportingMatches      []EvidenceMatch `json:"supportingMatches"`
	ContradictoryMatches   []EvidenceMatch `json:"contradictoryMatches"`
	DocumentationPresent   []string        `json:"documentationPresent"`
	ExclusionsTriggered    []string        `json:"exclusionsTriggered"`
	ConfidenceScore        float64         `json:"confidenceScore"`
	ConfidenceLabel        string          `json:"confidenceLabel,omitempty"`
	DocumentationState     string          `json:"documentationState,omitempty"`
	QueryDecisionType      string          `json:"queryDecisionType,omitempty"`
	AuditTrace             []string        `json:"auditTrace,omitempty"`
	ReasonsFired           []string        `json:"reasonsFired"`
	ProposedQueryDraft     *PhysicianQuery `json:"proposedQueryDraft,omitempty"`
}

// TimelineEvent structures extracted clinical facts chronologically.
type TimelineEvent struct {
	Stage   string `json:"stage"` // Admission/ED, H&P, Labs/Imaging, Progress/Meds, Discharge
	Source  string `json:"source"`
	Summary string `json:"summary"`
}

// ClinicalMetrics holds quantitatively parsed lab, diagnostic, and anthropometric values.
type ClinicalMetrics struct {
	HasLVEF            bool    `json:"hasLvef"`
	LVEFPercent        float64 `json:"lvefPercent,omitempty"`
	HFPhenotypeHint    string  `json:"hfPhenotypeHint,omitempty"` // HFrEF (<=40%), HFmrEF (41-49%), HFpEF (>=50%)
	HasCreatinine      bool    `json:"hasCreatinine"`
	CreatinineCurrent  float64 `json:"creatinineCurrent,omitempty"`
	CreatinineBaseline float64 `json:"creatinineBaseline,omitempty"`
	CreatinineDelta    float64 `json:"creatinineDelta,omitempty"`
	IsAKIByKDIGO       bool    `json:"isAkiByKdigo"`
	HasLactate         bool    `json:"hasLactate"`
	Lactate            float64 `json:"lactate,omitempty"`
	HasBNP             bool    `json:"hasBnp"`
	BNP                float64 `json:"bnp,omitempty"`
	HasABG             bool    `json:"hasAbg"`
	ABGpH              float64 `json:"abgPh,omitempty"`
	PaCO2              float64 `json:"paco2,omitempty"`
	PaO2               float64 `json:"pao2,omitempty"`
	HasBMI             bool    `json:"hasBmi"`
	BMI                float64 `json:"bmi,omitempty"`
	WeightLossPct      float64 `json:"weightLossPct,omitempty"`
	HasHgb             bool    `json:"hasHgb,omitempty"`
	Hgb                float64 `json:"hgb,omitempty"`
	HgbBaseline        float64 `json:"hgbBaseline,omitempty"`
	HasWBC             bool    `json:"hasWbc,omitempty"`
	WBC                float64 `json:"wbc,omitempty"`
	HasPlatelets       bool    `json:"hasPlatelets,omitempty"`
	Platelets          float64 `json:"platelets,omitempty"`
	HasINR             bool    `json:"hasInr,omitempty"`
	INR                float64 `json:"inr,omitempty"`
	HasSodium          bool    `json:"hasSodium,omitempty"`
	Sodium             float64 `json:"sodium,omitempty"`
	HasPotassium       bool    `json:"hasPotassium,omitempty"`
	Potassium          float64 `json:"potassium,omitempty"`
}

// PipelineRunResult captures all 11 stages of the CDI Automation Pipeline.
type PipelineRunResult struct {
	EngineVersion              string                 `json:"engineVersion,omitempty"`
	GuidelineVersion           string                 `json:"guidelineVersion,omitempty"`
	AuditID                    string                 `json:"auditId"`
	ClinicalDataExtractedCount int                    `json:"clinicalDataExtractedCount"`
	ProviderDocsExtractedCount int                    `json:"providerDocsExtractedCount"`
	ClinicalMetrics            ClinicalMetrics        `json:"clinicalMetrics"`
	Timeline                   []TimelineEvent        `json:"timeline"`
	DiagnosisComparisonNotes   []string               `json:"diagnosisComparisonNotes"`
	Evaluations                []RuleEvaluationResult `json:"evaluations"`
	QueryCandidatesCount       int                    `json:"queryCandidatesCount"`
	ManualReviewCount          int                    `json:"manualReviewCount"`
	ComplianceBlockedCount     int                    `json:"complianceBlockedCount"`
	GeneratedQueries           []PhysicianQuery       `json:"generatedQueries"`
	ExecutedAt                 time.Time              `json:"executedAt"`
}
