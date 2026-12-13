package usecase

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/otbeta/cdi-platform/internal/domain"
)

// AIAnalysisUsecase orchestrates PHI-safe AI chart extraction, firewall-gated query wording, and audit report synthesis.
type AIAnalysisUsecase struct {
	auditRepo      AuditRepository
	ruleRepo       RuleRepository
	queryRepo      QueryRepository
	queryAuditRepo QueryAuditRepository
	engine         *CDIEngine
	validator      *CodingValidator
	firewall       *ComplianceFirewall
	aiProvider     ClinicalAIProvider
}

func NewAIAnalysisUsecase(
	auditRepo AuditRepository,
	ruleRepo RuleRepository,
	queryRepo QueryRepository,
	queryAuditRepo QueryAuditRepository,
	engine *CDIEngine,
	validator *CodingValidator,
	firewall *ComplianceFirewall,
	aiProvider ClinicalAIProvider,
) *AIAnalysisUsecase {
	return &AIAnalysisUsecase{
		auditRepo:      auditRepo,
		ruleRepo:       ruleRepo,
		queryRepo:      queryRepo,
		queryAuditRepo: queryAuditRepo,
		engine:         engine,
		validator:      validator,
		firewall:       firewall,
		aiProvider:     aiProvider,
	}
}

// AnalyzeRawClinicalText redacts direct PHI, extracts structured clinical fields, and optionally updates the CDIAudit.
func (u *AIAnalysisUsecase) AnalyzeRawClinicalText(
	ctx context.Context,
	auditID string,
	rawText string,
	applyToAudit bool,
) (*domain.StructuredExtractionOutput, error) {
	if strings.TrimSpace(rawText) == "" {
		return nil, &domain.DomainError{Sentinel: domain.ErrInvalidInput, Message: "rawText is required"}
	}
	redactedText, redactedCount := RedactSafeHarborPHI(rawText)
	out, err := u.aiProvider.ExtractStructuredChart(ctx, redactedText)
	if err != nil {
		return nil, err
	}
	out.PHIRedacted = true
	out.RedactedEntityCount = redactedCount
	if out.ProviderMode == "" {
		out.ProviderMode = u.aiProvider.ProviderMode()
	}

	if applyToAudit && strings.TrimSpace(auditID) != "" && auditID != "draft" {
		audit, err := u.auditRepo.GetByID(ctx, auditID)
		if err != nil {
			return nil, err
		}
		applyExtractionToAudit(audit, out)
		audit.UpdatedAt = time.Now().UTC()
		if err := u.auditRepo.Update(ctx, audit); err != nil {
			return nil, err
		}
		out.UpdatedAudit = audit
	}
	return out, nil
}

// OCRImageInput represents one uploaded clinical image page for multi-image OCR.
type OCRImageInput struct {
	FileName    string
	MimeType    string
	ImageBase64 string
}

// AnalyzeClinicalImage performs OCR on a single uploaded clinical image.
func (u *AIAnalysisUsecase) AnalyzeClinicalImage(
	ctx context.Context,
	auditID string,
	imageBase64 string,
	mimeType string,
	applyToAudit bool,
) (*domain.StructuredExtractionOutput, error) {
	return u.AnalyzeClinicalImages(ctx, auditID, []OCRImageInput{{
		FileName:    "page-1",
		MimeType:    mimeType,
		ImageBase64: imageBase64,
	}}, applyToAudit)
}

// AnalyzeClinicalImages performs OCR across one or more clinical images, redacts Safe Harbor PHI, extracts structured fields, and optionally updates the CDIAudit.
func (u *AIAnalysisUsecase) AnalyzeClinicalImages(
	ctx context.Context,
	auditID string,
	images []OCRImageInput,
	applyToAudit bool,
) (*domain.StructuredExtractionOutput, error) {
	if len(images) == 0 {
		return nil, &domain.DomainError{Sentinel: domain.ErrInvalidInput, Message: "at least one image is required"}
	}

	ocrProvider, ok := u.aiProvider.(ClinicalImageOCRProvider)
	if !ok {
		return nil, &domain.DomainError{Sentinel: domain.ErrInvalidInput, Message: "configured AI provider does not support image OCR"}
	}

	type pageResult struct {
		text string
		err  error
	}
	results := make([]pageResult, len(images))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4) // cap concurrent OCR calls

	for idx, img := range images {
		wg.Add(1)
		go func(i int, item OCRImageInput) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			cleaned := strings.TrimSpace(item.ImageBase64)
			mimeType := strings.TrimSpace(item.MimeType)
			if pos := strings.Index(cleaned, ";base64,"); pos != -1 {
				if mimeType == "" {
					mimeType = strings.TrimPrefix(cleaned[:pos], "data:")
				}
				cleaned = cleaned[pos+8:]
			}
			if cleaned == "" {
				return
			}
			rawBytes, err := base64.StdEncoding.DecodeString(cleaned)
			if err != nil {
				results[i] = pageResult{err: fmt.Errorf("invalid base64 encoding on item %d", i+1)}
				return
			}
			isPDF := strings.Contains(strings.ToLower(mimeType), "pdf") ||
				strings.HasSuffix(strings.ToLower(item.FileName), ".pdf")
			if isPDF {
				pdfText, pdfErr := extractTextFromPDF(ctx, rawBytes, ocrProvider)
				if pdfErr != nil {
					results[i] = pageResult{err: fmt.Errorf("PDF item %d OCR failed: %s", i+1, pdfErr.Error())}
					return
				}
				results[i] = pageResult{text: strings.TrimSpace(pdfText)}
				return
			}
			pageText, err := ocrProvider.ExtractChartFromImage(ctx, rawBytes, mimeType)
			if err != nil {
				results[i] = pageResult{err: fmt.Errorf("page %d OCR failed: %s", i+1, err.Error())}
				return
			}
			results[i] = pageResult{text: strings.TrimSpace(pageText)}
		}(idx, img)
	}
	wg.Wait()

	var combined strings.Builder
	for idx, res := range results {
		if res.err != nil {
			return nil, &domain.DomainError{Sentinel: domain.ErrInvalidInput, Message: res.err.Error()}
		}
		if res.text != "" {
			if len(images) > 1 {
				label := strings.TrimSpace(images[idx].FileName)
				if label == "" {
					label = fmt.Sprintf("Page %d", idx+1)
				}
				combined.WriteString(fmt.Sprintf("--- %s ---\n", label))
			}
			combined.WriteString(res.text)
			combined.WriteString("\n\n")
		}
	}

	rawOCRText := strings.TrimSpace(combined.String())
	if rawOCRText == "" {
		return nil, &domain.DomainError{Sentinel: domain.ErrInvalidInput, Message: "OCR scan did not detect readable clinical text in the uploaded image(s)"}
	}

	redactedText, redactedCount := RedactSafeHarborPHI(rawOCRText)
	out, err := u.aiProvider.ExtractStructuredChart(ctx, redactedText)
	if err != nil {
		return nil, err
	}
	out.PHIRedacted = true
	out.RedactedEntityCount = redactedCount
	out.RawOcrText = redactedText
	if out.ProviderMode == "" {
		out.ProviderMode = u.aiProvider.ProviderMode()
	}

	if applyToAudit && strings.TrimSpace(auditID) != "" && auditID != "draft" {
		audit, err := u.auditRepo.GetByID(ctx, auditID)
		if err != nil {
			return nil, err
		}
		applyExtractionToAudit(audit, out)
		audit.UpdatedAt = time.Now().UTC()
		if err := u.auditRepo.Update(ctx, audit); err != nil {
			return nil, err
		}
		out.UpdatedAudit = audit
	}
	return out, nil
}

// RefineQueryWithAI asks the AI provider to polish neutral phrasing, then deterministically enforces ComplianceFirewall.
func (u *AIAnalysisUsecase) RefineQueryWithAI(
	ctx context.Context,
	queryID string,
	reviewer string,
) (*domain.PhysicianQuery, error) {
	q, err := u.queryRepo.GetByID(ctx, queryID)
	if err != nil {
		return nil, err
	}
	refinedText, err := u.aiProvider.RefineNonleadingQuery(ctx, *q)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(refinedText) == "" {
		return nil, &domain.DomainError{Sentinel: domain.ErrInvalidInput, Message: "AI provider returned empty query wording"}
	}

	existing, err := u.queryRepo.ListByAuditID(ctx, q.AuditID)
	if err != nil {
		return nil, err
	}

	candidate := *q
	candidate.NonleadingQueryText = strings.TrimSpace(refinedText)
	check := u.firewall.CheckQuery(candidate, nil, existing)

	if strings.TrimSpace(reviewer) == "" {
		reviewer = "CDI Specialist"
	}

	if !check.Passed {
		// Record rejected AI output in audit trail while preserving original safe wording
		if u.queryAuditRepo != nil {
			_ = u.queryAuditRepo.Append(ctx, &domain.QueryAuditEvent{
				ID:                generateID("qev"),
				QueryID:           q.ID,
				AuditID:           q.AuditID,
				EventType:         "AI_REFINEMENT_BLOCKED",
				Actor:             reviewer,
				ActorRole:         "AI_GUARDRAIL",
				PreviousStatus:    q.Status,
				NewStatus:         q.Status,
				Notes:             "ComplianceFirewall blocked AI-suggested query wording; original draft preserved.",
				QueryTextSnapshot: candidate.NonleadingQueryText,
				FirewallDecision:  check.FirewallDecision,
				ViolationCount:    len(check.Violations),
				CreatedAt:         time.Now().UTC(),
			})
		}
		blockedCopy := candidate
		blockedCopy.ComplianceResult = check
		return &blockedCopy, &domain.DomainError{
			Sentinel: domain.ErrComplianceBlocked,
			Message:  "AI-generated query refinement violated compliance firewall rules and was blocked",
		}
	}

	q.NonleadingQueryText = candidate.NonleadingQueryText
	q.ComplianceResult = check
	q.UpdatedAt = time.Now().UTC()
	if err := u.queryRepo.Update(ctx, q); err != nil {
		return nil, err
	}
	if u.queryAuditRepo != nil {
		_ = u.queryAuditRepo.Append(ctx, &domain.QueryAuditEvent{
			ID:                generateID("qev"),
			QueryID:           q.ID,
			AuditID:           q.AuditID,
			EventType:         "AI_REFINEMENT_APPLIED",
			Actor:             reviewer,
			ActorRole:         "AI_ASSISTANT",
			PreviousStatus:    q.Status,
			NewStatus:         q.Status,
			Notes:             "AI-refined query phrasing passed all ComplianceFirewall checks (" + u.aiProvider.ProviderMode() + ").",
			QueryTextSnapshot: q.NonleadingQueryText,
			FirewallDecision:  check.FirewallDecision,
			ViolationCount:    len(check.Violations),
			CreatedAt:         time.Now().UTC(),
		})
	}
	return q, nil
}

// GenerateAuditReport synthesizes a grounded Section 14 CDI Audit Report combining deterministic rules, coding checks, and AI narrative.
func (u *AIAnalysisUsecase) GenerateAuditReport(ctx context.Context, auditID string) (*domain.CDIAuditReport, error) {
	audit, err := u.auditRepo.GetByID(ctx, auditID)
	if err != nil {
		return nil, err
	}
	rules, err := u.ruleRepo.List(ctx, true)
	if err != nil {
		return nil, err
	}
	queries, err := u.queryRepo.ListByAuditID(ctx, auditID)
	if err != nil {
		return nil, err
	}

	// Evaluate read-only with existing queries suppressed cleanly so gap inventory reflects encounter state
	pipeline := u.engine.RunPipeline(audit, rules, nil)
	codingReport := u.validator.ValidateAuditCoding(audit)

	gaps := make([]domain.ReportGapItem, 0, len(pipeline.Evaluations))
	for _, ev := range pipeline.Evaluations {
		gaps = append(gaps, domain.ReportGapItem{
			RuleID:           ev.RuleID,
			RuleName:         ev.RuleName,
			Outcome:          ev.Outcome,
			GuidelineSource:  ev.GuidelineSource,
			DocumentationGap: ev.DocumentationGap,
			EvidenceCount:    len(ev.SupportingMatches),
		})
	}

	qSummary := make([]domain.ReportQueryItem, 0, len(queries))
	for _, q := range queries {
		qSummary = append(qSummary, domain.ReportQueryItem{
			QueryID:          q.ID,
			RuleID:           q.RuleID,
			Status:           q.Status,
			FirewallDecision: q.ComplianceResult.FirewallDecision,
			Issue:            q.DocumentationIssue,
			ProviderResponse: q.ProviderResponse,
		})
	}

	report := domain.CDIAuditReport{
		ReportID:                 generateID("rpt"),
		AuditID:                  audit.ID,
		EncounterID:              audit.Demographics.EncounterID,
		PatientMRN:               audit.Demographics.PatientMRN,
		AdmissionDate:            audit.Demographics.AdmissionDate,
		DischargeDate:            audit.Demographics.DischargeDate,
		PatientStatus:            audit.Demographics.PatientStatus,
		Auditor:                  audit.AuditInfo.Auditor,
		ReviewDate:               audit.AuditInfo.ReviewDate,
		ProposedPrincipalICD10CM: audit.CodingAudit.ProposedPrincipalICD10CM,
		WorkingMSDRG:             audit.CodingAudit.WorkingMSDRG,
		FinalMSDRG:               audit.CodingAudit.FinalMSDRG,
		SOIROM:                   audit.CodingAudit.SOIROM,
		SecondaryICD10AndPOA:     audit.CodingAudit.SecondaryICD10AndPOA,
		ProviderMode:             u.aiProvider.ProviderMode(),
		GuidelineCycle:           "FY 2027 ICD-10-CM (Oct 1, 2026 - Sep 30, 2027)",
		ClinicalMetrics:          pipeline.ClinicalMetrics,
		IdentifiedGaps:           gaps,
		QueryGovernanceSummary:   qSummary,
		CodingValidation:         codingReport,
		GeneratedAt:                 time.Now().UTC(),
		ClinicalIndicators:          buildClinicalIndicatorsSummary(audit),
		DocumentationClarifications: buildDocumentationClarifications(gaps, codingReport.Issues),
		PhysicianQueryStatements:    buildPhysicianQueryStatements(queries, gaps),
	}

	narrative, err := u.aiProvider.SynthesizeReportNarrative(ctx, report)
	if err == nil && narrative != nil {
		if narrative.ProviderMode != "" {
			report.ProviderMode = narrative.ProviderMode
		}
		report.ExecutiveSummary = narrative.ExecutiveSummary
		report.ClinicalTimelineNarrative = narrative.ClinicalTimelineNarrative
		report.RecommendationsNarrative = narrative.RecommendationsNarrative
	} else {
		report.ExecutiveSummary = buildFallbackExecutiveSummary(report)
		report.ClinicalTimelineNarrative = buildFallbackTimelineNarrative(pipeline.Timeline)
		report.RecommendationsNarrative = buildFallbackRecommendations(report)
	}

	report.MarkdownReport = renderMarkdownAuditReport(audit, &report)
	return &report, nil
}

func applyExtractionToAudit(audit *domain.CDIAudit, out *domain.StructuredExtractionOutput) {
	assignIfNonEmpty(&audit.EmergencyDepartment.ChiefComplaint, out.ChiefComplaint)
	assignIfNonEmpty(&audit.EmergencyDepartment.EDNotes, out.EDNotes)
	assignIfNonEmpty(&audit.EmergencyDepartment.EDDiagnoses, out.EDDiagnoses)
	assignIfNonEmpty(&audit.HistoryAndPhysical.HistoryOfPresentIllness, out.HPI)
	assignIfNonEmpty(&audit.HistoryAndPhysical.PastMedicalSurgicalHist, out.PastMedicalHistory)
	assignIfNonEmpty(&audit.HistoryAndPhysical.PhysicalExamination, out.PhysicalExam)
	assignIfNonEmpty(&audit.HistoryAndPhysical.AssessmentAndPlan, out.AssessmentAndPlan)
	assignIfNonEmpty(&audit.Diagnoses.PrincipalDiagnosis, out.PrincipalDiagnosis)
	assignIfNonEmpty(&audit.Diagnoses.SecondaryDiagnoses, out.SecondaryDiagnoses)
	assignIfNonEmpty(&audit.Diagnoses.DischargeDiagnoses, out.DischargeDiagnoses)
	assignIfNonEmpty(&audit.LaboratoryResults.CMPOrBMP, out.LabsSummary)
	assignIfNonEmpty(&audit.LaboratoryResults.Lactate, out.Lactate)
	assignIfNonEmpty(&audit.LaboratoryResults.TroponinOrBNP, out.TroponinOrBNP)
	assignIfNonEmpty(&audit.LaboratoryResults.CulturesAndMicrobiology, out.Cultures)
	assignIfNonEmpty(&audit.LaboratoryResults.ABGOrVBG, out.ABGOrVBG)
	assignIfNonEmpty(&audit.MedicationsTreatments.InpatientMedsAndIndication, out.Medications)
	assignIfNonEmpty(&audit.MedicationsTreatments.Antibiotics, out.Antibiotics)
	assignIfNonEmpty(&audit.RadiologyImaging.XRay, out.RadiologySummary)
	assignIfNonEmpty(&audit.CardiacRespiratory.EchocardiogramEF, out.EchocardiogramEF)
	assignIfNonEmpty(&audit.CardiacRespiratory.OxygenRequirements, out.RespiratorySupport)
	assignIfNonEmpty(&audit.Interdisciplinary.NutritionMalnutrition, out.NutritionAssessment)
}

func assignIfNonEmpty(dst *string, val string) {
	if strings.TrimSpace(val) != "" {
		*dst = strings.TrimSpace(val)
	}
}

func buildFallbackExecutiveSummary(r domain.CDIAuditReport) string {
	return fmt.Sprintf(
		"CDI documentation audit for Encounter %s evaluated %d clinical rule opportunity/opportunities under %s. Coding tabular & POA validation status: valid=%v (%d finding(s)). Active physician queries tracked: %d.",
		r.EncounterID, len(r.IdentifiedGaps), r.GuidelineCycle, r.CodingValidation.Valid, len(r.CodingValidation.Issues), len(r.QueryGovernanceSummary),
	)
}

func buildFallbackTimelineNarrative(timeline []domain.TimelineEvent) string {
	if len(timeline) == 0 {
		return "No chronological encounter events extracted yet."
	}
	parts := make([]string, 0, len(timeline))
	for _, t := range timeline {
		parts = append(parts, fmt.Sprintf("%s: %s", t.Stage, t.Summary))
	}
	return strings.Join(parts, "\n")
}

func buildFallbackRecommendations(r domain.CDIAuditReport) string {
	recs := make([]string, 0)
	for _, g := range r.IdentifiedGaps {
		if g.Outcome == domain.OutcomeQueryCandidate || g.Outcome == domain.OutcomeManualReview {
			recs = append(recs, fmt.Sprintf("- [%s] %s (%s)", g.RuleID, g.DocumentationGap, g.GuidelineSource))
		}
	}
	for _, iss := range r.CodingValidation.Issues {
		recs = append(recs, fmt.Sprintf("- [Coding %s] %s (%s)", iss.Severity, iss.Message, iss.GuidelineSection))
	}
	if len(recs) == 0 {
		return "No open documentation gaps or FY 2027 coding errors remain."
	}
	return strings.Join(recs, "\n")
}

func joinNonEmptyLabeled(parts [][2]string, fallback string) string {
	var out []string
	for _, p := range parts {
		val := strings.TrimSpace(p[1])
		if val == "" {
			continue
		}
		if strings.TrimSpace(p[0]) != "" {
			out = append(out, p[0]+": "+val)
		} else {
			out = append(out, val)
		}
	}
	if len(out) == 0 {
		return fallback
	}
	return strings.Join(out, "; ")
}

func extractVitalSignsFromAudit(audit *domain.CDIAudit) string {
	if audit == nil {
		return "Not documented in medical record."
	}
	candidates := [][2]string{
		{"ED", audit.EmergencyDepartment.EDNotes},
		{"Physical Exam", audit.HistoryAndPhysical.PhysicalExamination},
		{"Progress Notes", audit.PhysicianDocs.DailyProgressNotes},
		{"Oxygen/Respiratory", audit.CardiacRespiratory.OxygenRequirements},
	}
	keywords := []string{"bp ", "bp:", "blood pressure", "hr ", "hr:", "heart rate", "rr ", "rr:", "temp", "spo2", "o2 sat", "saturation", "bmi", "vitals", "mmhg", "bpm", "fever"}
	var matched []string
	for _, c := range candidates {
		text := strings.TrimSpace(c[1])
		if text == "" {
			continue
		}
		lower := strings.ToLower(text)
		for _, kw := range keywords {
			if strings.Contains(lower, kw) {
				matched = append(matched, c[0]+": "+text)
				break
			}
		}
	}
	if len(matched) == 0 {
		return "Not documented in medical record."
	}
	return strings.Join(matched, "; ")
}

func buildClinicalIndicatorsSummary(audit *domain.CDIAudit) domain.ClinicalIndicatorsSummary {
	const notDoc = "Not documented in medical record."
	if audit == nil {
		return domain.ClinicalIndicatorsSummary{
			HistoryAndPhysical:         notDoc,
			PhysicianProgressNotes:     notDoc,
			LaboratoryFindings:         notDoc,
			VitalSigns:                 notDoc,
			DiagnosticStudies:          notDoc,
			PhysicalExamination:        notDoc,
			TreatmentAndInterventions:  notDoc,
			AdditionalClinicalFindings: notDoc,
		}
	}

	hp := joinNonEmptyLabeled([][2]string{
		{"H&P", audit.HistoryAndPhysical.HistoryAndPhysical},
		{"HPI", audit.HistoryAndPhysical.HistoryOfPresentIllness},
		{"PMH/PSH", audit.HistoryAndPhysical.PastMedicalSurgicalHist},
		{"Assessment & Plan", audit.HistoryAndPhysical.AssessmentAndPlan},
	}, notDoc)

	prog := joinNonEmptyLabeled([][2]string{
		{"Daily Progress Notes", audit.PhysicianDocs.DailyProgressNotes},
		{"Consultations", audit.PhysicianDocs.ConsultationsSpecialists},
		{"Discharge Summary", audit.PhysicianDocs.DischargeSummary},
		{"Conflicting Documentation", audit.PhysicianDocs.ConflictingDocumentation},
	}, notDoc)

	labs := joinNonEmptyLabeled([][2]string{
		{"CBC", audit.LaboratoryResults.CBC},
		{"CMP/BMP", audit.LaboratoryResults.CMPOrBMP},
		{"ABG/VBG", audit.LaboratoryResults.ABGOrVBG},
		{"Lactate", audit.LaboratoryResults.Lactate},
		{"Troponin/BNP", audit.LaboratoryResults.TroponinOrBNP},
		{"Cultures/Microbiology", audit.LaboratoryResults.CulturesAndMicrobiology},
		{"Coagulation", audit.LaboratoryResults.Coagulation},
		{"Other Labs", audit.LaboratoryResults.OtherLabsAndTrends},
	}, notDoc)

	vitals := extractVitalSignsFromAudit(audit)

	diag := joinNonEmptyLabeled([][2]string{
		{"X-Ray", audit.RadiologyImaging.XRay},
		{"CT Scan", audit.RadiologyImaging.CTScan},
		{"MRI", audit.RadiologyImaging.MRI},
		{"Ultrasound", audit.RadiologyImaging.Ultrasound},
		{"PET/Nuclear", audit.RadiologyImaging.PETNuclear},
		{"Other Imaging", audit.RadiologyImaging.OtherImaging},
		{"EKG", audit.CardiacRespiratory.EKG},
		{"Echocardiogram/EF", audit.CardiacRespiratory.EchocardiogramEF},
		{"Stress Test", audit.CardiacRespiratory.StressTest},
		{"Cardiac Cath", audit.CardiacRespiratory.CardiacCatheterization},
	}, notDoc)

	pe := strings.TrimSpace(audit.HistoryAndPhysical.PhysicalExamination)
	if pe == "" {
		pe = notDoc
	}

	tx := joinNonEmptyLabeled([][2]string{
		{"Inpatient Medications", audit.MedicationsTreatments.InpatientMedsAndIndication},
		{"Antibiotics", audit.MedicationsTreatments.Antibiotics},
		{"IV Fluids/Vasopressors", audit.MedicationsTreatments.IVFluidsAndVasopressors},
		{"IV Fluids", audit.MedicationsTreatments.IVFluids},
		{"Other Medications", audit.MedicationsTreatments.OtherMedications},
		{"Home Medications", audit.MedicationsTreatments.HomeMedications},
		{"Other Treatments", audit.MedicationsTreatments.OtherTreatmentsAndResponse},
		{"Operative Report", audit.SurgeryProcedures.OperativeReport},
		{"Procedures", audit.SurgeryProcedures.ProcedureNotes},
		{"Implants/Devices", audit.SurgeryProcedures.ImplantsDevices},
		{"Mechanical Ventilation/BiPAP", audit.CardiacRespiratory.MechanicalVentilation},
		{"Oxygen Support", audit.CardiacRespiratory.OxygenRequirements},
		{"Clinical Validation Treatment", audit.ClinicalValidation.Treatment},
	}, notDoc)

	addl := joinNonEmptyLabeled([][2]string{
		{"ED Chief Complaint", audit.EmergencyDepartment.ChiefComplaint},
		{"ED Notes", audit.EmergencyDepartment.EDNotes},
		{"ED Diagnoses", audit.EmergencyDepartment.EDDiagnoses},
		{"Nutrition/Malnutrition", audit.Interdisciplinary.NutritionMalnutrition},
		{"Wound Care/Pressure Injury", audit.Interdisciplinary.WoundCarePressureUlc},
		{"PT/OT/Speech", audit.Interdisciplinary.PTOTSpeechTherapy},
		{"Contradictory Findings", audit.ClinicalValidation.ContradictoryFindings},
		{"Uncertain/Conflicting Diagnoses", audit.Diagnoses.UncertainOrConflictingDiag},
	}, notDoc)

	return domain.ClinicalIndicatorsSummary{
		HistoryAndPhysical:         hp,
		PhysicianProgressNotes:     prog,
		LaboratoryFindings:         labs,
		VitalSigns:                 vitals,
		DiagnosticStudies:          diag,
		PhysicalExamination:        pe,
		TreatmentAndInterventions:  tx,
		AdditionalClinicalFindings: addl,
	}
}

func buildDocumentationClarifications(gaps []domain.ReportGapItem, codingIssues []domain.CodingValidationIssue) []string {
	var out []string
	for _, g := range gaps {
		if g.Outcome == domain.OutcomeNoQuery {
			continue
		}
		gap := strings.TrimSpace(g.DocumentationGap)
		name := strings.TrimSpace(g.RuleName)
		if name != "" && gap != "" {
			out = append(out, fmt.Sprintf("%s: %s", name, gap))
		} else if gap != "" {
			out = append(out, gap)
		} else if name != "" {
			out = append(out, name)
		}
	}
	for _, iss := range codingIssues {
		msg := strings.TrimSpace(iss.Message)
		if msg != "" {
			out = append(out, msg)
		}
	}
	if len(out) == 0 {
		return []string{"No documentation discrepancies, ambiguities, or missing specificity were identified for this encounter."}
	}
	return out
}

func buildPhysicianQueryStatements(queries []domain.PhysicianQuery, gaps []domain.ReportGapItem) []string {
	var out []string
	seen := map[string]bool{}
	for _, q := range queries {
		qText := strings.TrimSpace(q.NonleadingQueryText)
		if strings.HasPrefix(strings.ToLower(qText), "based on your clinical judgment") {
			if !seen[qText] {
				seen[qText] = true
				out = append(out, qText)
			}
			continue
		}
		issue := strings.TrimSpace(q.DocumentationIssue)
		if issue == "" {
			issue = strings.TrimSpace(q.RuleID)
		}
		stmt := fmt.Sprintf("Based on your clinical judgment and the clinical findings documented above, please clarify %s for this encounter.", strings.TrimSuffix(issue, "."))
		if !seen[stmt] {
			seen[stmt] = true
			out = append(out, stmt)
		}
	}
	if len(out) == 0 {
		for _, g := range gaps {
			if g.Outcome != domain.OutcomeQueryCandidate && g.Outcome != domain.OutcomeManualReview {
				continue
			}
			name := strings.TrimSpace(g.RuleName)
			if name == "" {
				continue
			}
			stmt := fmt.Sprintf("Based on your clinical judgment and the clinical findings documented above, please clarify %s for this encounter.", strings.TrimSuffix(name, "."))
			if !seen[stmt] {
				seen[stmt] = true
				out = append(out, stmt)
			}
		}
	}
	if len(out) == 0 {
		return []string{"Based on your clinical judgment and the clinical findings documented above, no additional physician clarification is required for this encounter."}
	}
	return out
}

func renderMarkdownAuditReport(audit *domain.CDIAudit, r *domain.CDIAuditReport) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("# CDI Documentation Audit Report — %s\n\n", r.EncounterID))
	b.WriteString(fmt.Sprintf("- **Report ID:** %s | **Audit ID:** %s | **MRN:** %s\n", r.ReportID, r.AuditID, r.PatientMRN))
	b.WriteString(fmt.Sprintf("- **Guideline Cycle:** %s\n", r.GuidelineCycle))
	b.WriteString(fmt.Sprintf("- **Generated At:** %s\n\n", r.GeneratedAt.Format(time.RFC3339)))

	ci := r.ClinicalIndicators
	b.WriteString("## Clinical Indicators\n\n")
	b.WriteString("The following clinical findings are documented in the patient's medical record:\n\n")
	b.WriteString(fmt.Sprintf("- **History and Physical:** %s\n", ci.HistoryAndPhysical))
	b.WriteString(fmt.Sprintf("- **Physician Progress Notes:** %s\n", ci.PhysicianProgressNotes))
	b.WriteString(fmt.Sprintf("- **Laboratory Findings:** %s\n", ci.LaboratoryFindings))
	b.WriteString(fmt.Sprintf("- **Vital Signs:** %s\n", ci.VitalSigns))
	b.WriteString(fmt.Sprintf("- **Diagnostic Studies:** %s\n", ci.DiagnosticStudies))
	b.WriteString(fmt.Sprintf("- **Physical Examination:** %s\n", ci.PhysicalExamination))
	b.WriteString(fmt.Sprintf("- **Treatment and Interventions:** %s\n", ci.TreatmentAndInterventions))
	b.WriteString(fmt.Sprintf("- **Additional Clinical Findings:** %s\n\n", ci.AdditionalClinicalFindings))

	b.WriteString("## Documentation Clarification\n\n")
	for _, c := range r.DocumentationClarifications {
		b.WriteString(fmt.Sprintf("- %s\n", c))
	}
	b.WriteString("\n")

	b.WriteString("## Physician Query\n\n")
	for _, q := range r.PhysicianQueryStatements {
		b.WriteString(fmt.Sprintf("- %s\n", q))
	}
	return b.String()
}

func extractTextFromPDF(ctx context.Context, pdfBytes []byte, ocrProvider ClinicalImageOCRProvider) (string, error) {
	tmpDir, err := os.MkdirTemp("", "cdi-pdf-ocr-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmpDir)

	pdfPath := filepath.Join(tmpDir, "input.pdf")
	if err := os.WriteFile(pdfPath, pdfBytes, 0o600); err != nil {
		return "", err
	}

	// 1. Fast path: digital PDF text extraction via pdftotext
	if pdftotextPath, err := exec.LookPath("pdftotext"); err == nil {
		if out, err := exec.CommandContext(ctx, pdftotextPath, pdfPath, "-").Output(); err == nil {
			if txt := strings.TrimSpace(string(out)); len(txt) >= 20 {
				return txt, nil
			}
		}
	}

	// 2. Scanned PDF fallback: rasterize pages with pdftoppm and OCR each page
	pdftoppmPath, err := exec.LookPath("pdftoppm")
	if err != nil {
		return "", fmt.Errorf("scanned PDF OCR requires poppler-utils (pdftoppm) installed on the server")
	}
	prefix := filepath.Join(tmpDir, "page")
	if err := exec.CommandContext(ctx, pdftoppmPath, "-png", "-r", "200", "-f", "1", "-l", "20", pdfPath, prefix).Run(); err != nil {
		return "", fmt.Errorf("pdftoppm failed: %w", err)
	}

	pageFiles, err := filepath.Glob(prefix + "-*.png")
	if err != nil || len(pageFiles) == 0 {
		return "", fmt.Errorf("no pages rendered from PDF")
	}
	sort.Strings(pageFiles)

	type pdfPageRes struct {
		text string
		err  error
	}
	pageResults := make([]pdfPageRes, len(pageFiles))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4)

	for idx, pFile := range pageFiles {
		wg.Add(1)
		go func(i int, path string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			imgBytes, err := os.ReadFile(path)
			if err != nil {
				return
			}
			txt, err := ocrProvider.ExtractChartFromImage(ctx, imgBytes, "image/png")
			pageResults[i] = pdfPageRes{text: strings.TrimSpace(txt), err: err}
		}(idx, pFile)
	}
	wg.Wait()

	var combined strings.Builder
	for idx, res := range pageResults {
		if res.err != nil {
			return "", res.err
		}
		if res.text != "" {
			combined.WriteString(fmt.Sprintf("--- PDF Page %d ---\n%s\n\n", idx+1, res.text))
		}
	}
	return strings.TrimSpace(combined.String()), nil
}
