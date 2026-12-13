package domain

import "time"

// ExtractedFieldSpan preserves verbatim clinical provenance for any AI/NLP extracted chart field.
type ExtractedFieldSpan struct {
	Section    string  `json:"section"`
	Field      string  `json:"field"`
	Value      string  `json:"value"`
	QuoteSpan  string  `json:"quoteSpan"`
	Confidence float64 `json:"confidence"`
}

// StructuredExtractionOutput represents the non-diagnostic chart extraction returned by an AI or NLP parser.
type StructuredExtractionOutput struct {
	ProviderMode         string               `json:"providerMode"`
	PHIRedacted          bool                 `json:"phiRedacted"`
	RedactedEntityCount  int                  `json:"redactedEntityCount"`
	RawOcrText           string               `json:"rawOcrText,omitempty"`
	ChiefComplaint       string               `json:"chiefComplaint"`
	EDNotes              string               `json:"edNotes"`
	EDDiagnoses          string               `json:"edDiagnoses"`
	HPI                  string               `json:"hpi"`
	PastMedicalHistory   string               `json:"pastMedicalHistory"`
	PhysicalExam         string               `json:"physicalExam"`
	AssessmentAndPlan    string               `json:"assessmentAndPlan"`
	PrincipalDiagnosis   string               `json:"principalDiagnosis"`
	SecondaryDiagnoses   string               `json:"secondaryDiagnoses"`
	DischargeDiagnoses   string               `json:"dischargeDiagnoses"`
	LabsSummary          string               `json:"labsSummary"`
	Lactate              string               `json:"lactate"`
	TroponinOrBNP        string               `json:"troponinOrBnp"`
	Cultures             string               `json:"cultures"`
	ABGOrVBG             string               `json:"abgOrVbg"`
	Medications          string               `json:"medications"`
	Antibiotics          string               `json:"antibiotics"`
	RadiologySummary     string               `json:"radiologySummary"`
	EchocardiogramEF     string               `json:"echocardiogramEf"`
	RespiratorySupport   string               `json:"respiratorySupport"`
	NutritionAssessment  string               `json:"nutritionAssessment"`
	UpdatedAudit         *CDIAudit            `json:"updatedAudit,omitempty"`
	ExtractedSpans       []ExtractedFieldSpan `json:"extractedSpans"`
}

// NarrativeSynthesis captures grounded executive/clinical narrative generated from verified audit data.
type NarrativeSynthesis struct {
	ProviderMode              string   `json:"providerMode"`
	ExecutiveSummary          string   `json:"executiveSummary"`
	ClinicalTimelineNarrative string   `json:"clinicalTimelineNarrative"`
	RecommendationsNarrative  string   `json:"recommendationsNarrative"`
	AdditionalObservations    []string `json:"additionalObservations,omitempty"`
}

// ReportGapItem summarizes a triggered CDI rule evaluation for the final audit report.
type ReportGapItem struct {
	RuleID           string      `json:"ruleId"`
	RuleName         string      `json:"ruleName"`
	Outcome          RuleOutcome `json:"outcome"`
	GuidelineSource  string      `json:"guidelineSource"`
	DocumentationGap string      `json:"documentationGap"`
	EvidenceCount    int         `json:"evidenceCount"`
}

// ReportQueryItem summarizes a physician query and its governance state in the final report.
type ReportQueryItem struct {
	QueryID          string           `json:"queryId"`
	RuleID           string           `json:"ruleId"`
	Status           QueryStatus      `json:"status"`
	FirewallDecision FirewallDecision `json:"firewallDecision"`
	Issue            string           `json:"issue"`
	ProviderResponse string           `json:"providerResponse,omitempty"`
}

// ClinicalIndicatorsSummary holds the 8 structured clinical evidence lines for the CDI Report.
type ClinicalIndicatorsSummary struct {
	HistoryAndPhysical         string `json:"historyAndPhysical"`
	PhysicianProgressNotes     string `json:"physicianProgressNotes"`
	LaboratoryFindings         string `json:"laboratoryFindings"`
	VitalSigns                 string `json:"vitalSigns"`
	DiagnosticStudies          string `json:"diagnosticStudies"`
	PhysicalExamination        string `json:"physicalExamination"`
	TreatmentAndInterventions  string `json:"treatmentAndInterventions"`
	AdditionalClinicalFindings string `json:"additionalClinicalFindings"`
}

// CDIAuditReport is the structured + Markdown executive deliverable grounded in verified engine & coding results.
type CDIAuditReport struct {
	ReportID                   string                    `json:"reportId"`
	AuditID                    string                    `json:"auditId"`
	EncounterID                string                    `json:"encounterId"`
	PatientMRN                 string                    `json:"patientMrn"`
	AdmissionDate              string                    `json:"admissionDate,omitempty"`
	DischargeDate              string                    `json:"dischargeDate,omitempty"`
	PatientStatus              string                    `json:"patientStatus,omitempty"`
	Auditor                    string                    `json:"auditor,omitempty"`
	ReviewDate                 string                    `json:"reviewDate,omitempty"`
	ProposedPrincipalICD10CM   string                    `json:"proposedPrincipalIcd10Cm,omitempty"`
	WorkingMSDRG               string                    `json:"workingMsDrg,omitempty"`
	FinalMSDRG                 string                    `json:"finalMsDrg,omitempty"`
	SOIROM                     string                    `json:"soiRom,omitempty"`
	SecondaryICD10AndPOA       []DiagnosisEntry          `json:"secondaryIcd10AndPoa,omitempty"`
	ProviderMode               string                    `json:"providerMode"`
	GuidelineCycle             string                    `json:"guidelineCycle"`
	ClinicalIndicators         ClinicalIndicatorsSummary `json:"clinicalIndicators"`
	DocumentationClarifications []string                 `json:"documentationClarifications"`
	PhysicianQueryStatements   []string                  `json:"physicianQueryStatements"`
	ExecutiveSummary           string                    `json:"executiveSummary"`
	ClinicalTimelineNarrative string                 `json:"clinicalTimelineNarrative"`
	ClinicalMetrics           ClinicalMetrics        `json:"clinicalMetrics"`
	IdentifiedGaps            []ReportGapItem        `json:"identifiedGaps"`
	QueryGovernanceSummary    []ReportQueryItem      `json:"queryGovernanceSummary"`
	CodingValidation          CodingValidationReport `json:"codingValidation"`
	RecommendationsNarrative  string                 `json:"recommendationsNarrative"`
	MarkdownReport            string                 `json:"markdownReport"`
	GeneratedAt               time.Time              `json:"generatedAt"`
}
