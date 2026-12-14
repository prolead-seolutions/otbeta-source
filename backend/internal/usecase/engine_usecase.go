package usecase

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/otbeta/cdi-platform/internal/domain"
)

// CDIEngine executes the 11-stage deterministic CDI automation pipeline.
type CDIEngine struct {
	firewall *ComplianceFirewall
}

// NewCDIEngine constructs a CDIEngine with its ComplianceFirewall.
func NewCDIEngine(firewall *ComplianceFirewall) *CDIEngine {
	return &CDIEngine{firewall: firewall}
}

// RunPipeline evaluates an audit against active CDI rules without mutating repositories directly.
func (e *CDIEngine) RunPipeline(
	audit *domain.CDIAudit,
	rules []domain.CDIRule,
	existingQueries []domain.PhysicianQuery,
) domain.PipelineRunResult {
	// Stage 1 & 2: Clinical Data & Provider Documentation Extraction + Quantitative Metrics
	clinicalSnippets := audit.ClinicalEvidenceSources()
	providerSnippets := audit.ProviderDiagnosisSources()
	metrics := ExtractClinicalMetrics(audit)

	// Stage 3: Clinical Timeline Assembly
	timeline := buildTimeline(audit)

	// Stage 4: Diagnosis / Documentation Comparison
	comparisonNotes := buildComparisonNotes(audit, providerSnippets, clinicalSnippets)

	evaluations := make([]domain.RuleEvaluationResult, 0, len(rules))
	generatedQueries := make([]domain.PhysicianQuery, 0)
	queryCandidateCount := 0
	manualReviewCount := 0
	complianceBlockedCount := 0

	// Evaluate highest priority and specificity/terminology rules first so family consolidation preserves primary gap queries.
	orderedRules := append([]domain.CDIRule(nil), rules...)
	sort.SliceStable(orderedRules, func(i, j int) bool {
		ri, rj := priorityRank(orderedRules[i].Priority), priorityRank(orderedRules[j].Priority)
		if ri != rj {
			return ri < rj
		}
		if orderedRules[i].GapType != orderedRules[j].GapType {
			if orderedRules[i].GapType == domain.GapSpecificity {
				return true
			}
			if orderedRules[j].GapType == domain.GapSpecificity {
				return false
			}
		}
		return orderedRules[i].RuleID < orderedRules[j].RuleID
	})

	firedFamilies := make(map[string]bool)
	for _, rule := range orderedRules {
		if !rule.Active {
			continue
		}
		eval := e.evaluateRule(audit, rule, metrics, providerSnippets, clinicalSnippets, append(existingQueries, generatedQueries...))
		if eval == nil {
			continue
		}

		// Cross-family consolidation: suppress broader/redundant family when a more specific family already fired
		if eval.Outcome == domain.OutcomeQueryCandidate || eval.Outcome == domain.OutcomeManualReview {
			if superseding, ok := familySupersededBy[rule.ClinicalFamily]; ok && firedFamilies[superseding] {
				eval.Outcome = domain.OutcomeSuppressed
				eval.QueryDecisionType = "SUPPRESSED"
				eval.DocumentationGap = fmt.Sprintf("Query consolidated/suppressed because %s already covers this clinical condition.", superseding)
				eval.ReasonsFired = append(eval.ReasonsFired, eval.DocumentationGap)
				eval.AuditTrace = append(eval.AuditTrace, "consolidation: suppressed by "+superseding)
			}
		}

		// Stage 10 & 11: Query Generation & Compliance Firewall Validation
		if eval.Outcome == domain.OutcomeQueryCandidate || eval.Outcome == domain.OutcomeManualReview {
			firedFamilies[rule.ClinicalFamily] = true
			draft := e.buildQueryDraft(audit, rule, eval, metrics)
			check := e.firewall.CheckQuery(draft, eval, append(existingQueries, generatedQueries...))
			draft.ComplianceResult = check

			if !check.Passed {
				draft.Status = domain.QueryStatusComplianceBlocked
				complianceBlockedCount++
				eval.Outcome = domain.OutcomeSuppressed
				eval.QueryDecisionType = "COMPLIANCE_BLOCK"
				eval.ReasonsFired = append(eval.ReasonsFired, "Compliance firewall blocked generated query")
				eval.AuditTrace = append(eval.AuditTrace, "compliance_firewall: BLOCKED")
			} else if eval.Outcome == domain.OutcomeManualReview || check.FirewallDecision == domain.FirewallManualReview {
				draft.Status = domain.QueryStatusPendingCDIReview
				manualReviewCount++
				eval.AuditTrace = append(eval.AuditTrace, "compliance_firewall: PASS -> pending_cdi_review (manual_review)")
			} else {
				draft.Status = domain.QueryStatusPendingCDIReview
				queryCandidateCount++
				eval.AuditTrace = append(eval.AuditTrace, "compliance_firewall: PASS -> pending_cdi_review")
			}
			eval.ProposedQueryDraft = &draft
			if draft.Status != domain.QueryStatusSuppressed {
				generatedQueries = append(generatedQueries, draft)
			}
		}

		evaluations = append(evaluations, *eval)
	}

	return domain.PipelineRunResult{
		EngineVersion:              "CDI_RULES_FY2027_1.0",
		GuidelineVersion:           "FY2027",
		AuditID:                    audit.ID,
		ClinicalDataExtractedCount: len(clinicalSnippets),
		ProviderDocsExtractedCount: len(providerSnippets),
		ClinicalMetrics:            metrics,
		Timeline:                   timeline,
		DiagnosisComparisonNotes:   comparisonNotes,
		Evaluations:                evaluations,
		QueryCandidatesCount:       queryCandidateCount,
		ManualReviewCount:          manualReviewCount,
		ComplianceBlockedCount:     complianceBlockedCount,
		GeneratedQueries:           generatedQueries,
		ExecutedAt:                 time.Now().UTC(),
	}
}

func (e *CDIEngine) evaluateRule(
	audit *domain.CDIAudit,
	rule domain.CDIRule,
	metrics domain.ClinicalMetrics,
	providerSnippets []domain.ClinicalSourceSnippet,
	clinicalSnippets []domain.ClinicalSourceSnippet,
	existingQueries []domain.PhysicianQuery,
) *domain.RuleEvaluationResult {
	// Stage 5: Check Trigger activation (negation-aware)
	var triggerMatches []domain.EvidenceMatch
	if rule.TriggerInEvidenceOnly {
		triggerMatches = findAffirmedMatches(clinicalSnippets, rule.TriggerKeywords)
	} else if rule.GapType == domain.GapSpecificity {
		// FY 2027 Sec. I.B.14: Specificity rules only fire when the diagnosis is affirmed in provider documentation.
		triggerMatches = findAffirmedMatches(providerSnippets, rule.TriggerKeywords)
	} else {
		allSnippets := append([]domain.ClinicalSourceSnippet{}, providerSnippets...)
		allSnippets = append(allSnippets, clinicalSnippets...)
		triggerMatches = findAffirmedMatches(allSnippets, rule.TriggerKeywords)
	}

	if len(triggerMatches) == 0 {
		catLower := strings.ToLower(rule.ClinicalCategory)
		if (strings.Contains(catLower, "hyponatremia") && metrics.HasSodium && metrics.Sodium < 130) ||
			(strings.Contains(catLower, "hyperkalemia") && metrics.HasPotassium && metrics.Potassium >= 5.5) {
			triggerMatches = quantitativeMatchesForRule(rule, metrics)
		}
	}
	if len(triggerMatches) == 0 {
		return nil // Rule not triggered on this chart
	}

	reasons := []string{
		fmt.Sprintf("Triggered by %s (%s)", triggerMatches[0].Indicator, triggerMatches[0].Source),
	}

	// Stage 6: Check if required specificity/documentation already exists in provider documentation
	docMatches := findAffirmedMatches(providerSnippets, rule.DocumentationRequired)
	docPresent := make([]string, 0, len(docMatches))
	for _, m := range docMatches {
		docPresent = append(docPresent, fmt.Sprintf("%s (%s)", m.Indicator, m.Source))
	}

	// Stage 7: Clinical-support validation + Quantitative Biomarker thresholds
	reqMatches := findAffirmedMatches(clinicalSnippets, rule.RequiredIndicators)
	supMatches := findAffirmedMatches(clinicalSnippets, rule.SupportingIndicators)
	quantMatches := quantitativeMatchesForRule(rule, metrics)
	allSupporting := append(append(reqMatches, supMatches...), quantMatches...)
	contradictMatches := findKeywordMatches(
		append(append([]domain.ClinicalSourceSnippet{}, providerSnippets...), clinicalSnippets...),
		rule.ContradictoryIndicators,
	)
	contradictMatches = append(contradictMatches, quantitativeContradictionsForRule(rule, docPresent, metrics)...)

	// Add clinician-validation contradictory field directly if populated
	if strings.TrimSpace(audit.ClinicalValidation.ContradictoryFindings) != "" {
		contradictMatches = append(contradictMatches, domain.EvidenceMatch{
			Indicator: "Clinical Validation Contradictory Findings",
			Source:    "Clinical Validation",
			Excerpt:   truncateText(audit.ClinicalValidation.ContradictoryFindings, 140),
		})
	}

	// Stage 8: Exclusion & duplicate suppression
	exclusions := findKeywordMatches(
		append(append([]domain.ClinicalSourceSnippet{}, providerSnippets...), clinicalSnippets...),
		rule.ExclusionCriteria,
	)
	exclusionLabels := make([]string, 0, len(exclusions))
	for _, ex := range exclusions {
		exclusionLabels = append(exclusionLabels, ex.Indicator)
	}

	outcome := domain.OutcomeNoQuery
	gapDesc := "Documentation appears complete for rule criteria."
	confidence := 0.90
	docState := "DOCUMENTED_COMPLETE"
	decisionType := "NO_QUERY"
	trace := []string{
		fmt.Sprintf("candidate_detected: %s (%d trigger match(es))", rule.RuleID, len(triggerMatches)),
		fmt.Sprintf("provider_documentation: %d match(es)", len(docMatches)),
		fmt.Sprintf("clinical_support: %d indicator(s), %d contradiction(s)", len(allSupporting), len(contradictMatches)),
	}

	if len(exclusionLabels) > 0 {
		outcome = domain.OutcomeSuppressed
		docState = "DOCUMENTED_COMPLETE"
		decisionType = "SUPPRESSED"
		gapDesc = "Query suppressed by exclusion criteria: " + strings.Join(exclusionLabels, ", ")
		reasons = append(reasons, gapDesc)
		trace = append(trace, "suppression: excluded ("+strings.Join(exclusionLabels, ", ")+")")
	} else if hasActiveDuplicate(existingQueries, rule.RuleID, rule.ClinicalFamily) {
		outcome = domain.OutcomeSuppressed
		decisionType = "SUPPRESSED"
		gapDesc = "Query suppressed because an open or answered query already exists for this rule or condition family."
		reasons = append(reasons, gapDesc)
		trace = append(trace, "suppression: duplicate active/answered query in family "+rule.ClinicalFamily)
	} else if len(rule.DocumentationRequired) > 0 && len(docMatches) > 0 && len(contradictMatches) == 0 {
		outcome = domain.OutcomeNoQuery
		docState = "DOCUMENTED_COMPLETE"
		decisionType = "NO_QUERY"
		gapDesc = "Required specificity/clarification already documented by provider."
		reasons = append(reasons, "Complete documentation found: "+strings.Join(docPresent, "; "))
		trace = append(trace, "specificity_check: complete -> NO_QUERY")
	} else if len(contradictMatches) > 0 {
		outcome = domain.OutcomeManualReview
		docState = "DOCUMENTED_CONFLICTING"
		decisionType = "MANUAL_CDI_REVIEW"
		gapDesc = fmt.Sprintf("Contradictory evidence detected for %s; CDI manual review required before querying.", rule.ClinicalCategory)
		reasons = append(reasons, "Conflicting documentation/indicators detected")
		confidence = 0.62
		trace = append(trace, "conflict_check: contradiction detected -> MANUAL_CDI_REVIEW")
	} else {
		threshold := rule.QueryThreshold
		if threshold <= 0 {
			threshold = 1
		}
		if len(rule.RequiredIndicators) > 0 && len(reqMatches) < threshold && len(allSupporting) < threshold {
			outcome = domain.OutcomeNoQuery
			docState = "INSUFFICIENT_EVIDENCE"
			decisionType = "NO_QUERY"
			gapDesc = "Insufficient supporting clinical indicators to meet compliant query threshold."
			reasons = append(reasons, fmt.Sprintf("Found %d indicator(s); threshold is %d", len(allSupporting), threshold))
			confidence = 0.45
			trace = append(trace, fmt.Sprintf("threshold_check: %d < %d -> NO_QUERY", len(allSupporting), threshold))
		} else {
			outcome = domain.OutcomeQueryCandidate
			gapDesc = buildGapDescription(rule, triggerMatches)
			reasons = append(reasons, fmt.Sprintf("Documentation gap (%s) supported by %d clinical indicator(s)", rule.GapType, len(allSupporting)))
			confidence = computeConfidence(len(allSupporting), len(contradictMatches))
			docState, decisionType = classifyGapDecision(rule.GapType)
			trace = append(trace, fmt.Sprintf("query_decision: %s (%s)", decisionType, docState))
		}
	}

	return &domain.RuleEvaluationResult{
		RuleID:               rule.RuleID,
		RuleName:             rule.RuleName,
		RuleVersion:          rule.RuleVersion,
		GuidelineSource:      rule.GuidelineSource,
		ClinicalCategory:     rule.ClinicalCategory,
		ClinicalFamily:       rule.ClinicalFamily,
		GapType:              rule.GapType,
		Priority:             rule.Priority,
		Outcome:              outcome,
		DocumentationGap:     gapDesc,
		SupportingMatches:    allSupporting,
		ContradictoryMatches: contradictMatches,
		DocumentationPresent: docPresent,
		ExclusionsTriggered:  exclusionLabels,
		ConfidenceScore:      confidence,
		ConfidenceLabel:      confidenceLabel(confidence),
		DocumentationState:   docState,
		QueryDecisionType:    decisionType,
		AuditTrace:           trace,
		ReasonsFired:         reasons,
	}
}

func (e *CDIEngine) buildQueryDraft(audit *domain.CDIAudit, rule domain.CDIRule, eval *domain.RuleEvaluationResult, metrics domain.ClinicalMetrics) domain.PhysicianQuery {
	evidenceParts := make([]string, 0, len(eval.SupportingMatches))
	for _, m := range eval.SupportingMatches {
		evidenceParts = append(evidenceParts, fmt.Sprintf("[%s] %s (%s)", m.Source, m.Indicator, m.Excerpt))
	}
	evidenceSummary := strings.Join(evidenceParts, "; ")
	if evidenceSummary == "" {
		evidenceSummary = "Chart trigger noted in encounter documentation."
	}

	queryText := strings.ReplaceAll(rule.QueryTemplate, "{{EVIDENCE}}", evidenceSummary)
	if strings.TrimSpace(queryText) == "" {
		queryText = fmt.Sprintf(
			"Based on the documented clinical findings (%s), could you clarify the %s status/specificity in the medical record?",
			evidenceSummary, rule.ClinicalCategory,
		)
	}

	options := make([]domain.QueryOption, 0, len(rule.AllowedResponses)+2)
	hasOther := false
	hasUnable := false
	for _, resp := range rule.AllowedResponses {
		lower := strings.ToLower(resp)
		isEscape := strings.Contains(lower, "other") || strings.Contains(lower, "unable to determine")
		if !isOptionClinicallyConsistent(rule.ClinicalCategory, lower, isEscape, metrics) {
			continue
		}
		if strings.Contains(lower, "other") {
			hasOther = true
		}
		if strings.Contains(lower, "unable to determine") {
			hasUnable = true
		}
		options = append(options, domain.QueryOption{
			Label:            resp,
			EvidenceCitation: evidenceSummary,
			IsEscapeOption:   isEscape,
		})
	}
	if rule.QueryType == domain.QueryTypeMultipleChoice {
		if !hasOther {
			options = append(options, domain.QueryOption{Label: "Other (please specify)", IsEscapeOption: true})
		}
		if !hasUnable {
			options = append(options, domain.QueryOption{Label: "Clinically unable to determine", IsEscapeOption: true})
		}
	}

	now := time.Now().UTC()
	return domain.PhysicianQuery{
		AuditID:                   audit.ID,
		RuleID:                    rule.RuleID,
		ClinicalFamily:            rule.ClinicalFamily,
		RuleVersion:               rule.RuleVersion,
		GuidelineSource:           rule.GuidelineSource,
		DocumentationIssue:        eval.DocumentationGap,
		ClinicalEvidenceAndSource: evidenceSummary,
		NonleadingQueryText:       queryText,
		QueryType:                 rule.QueryType,
		Options:                   options,
		Status:                    domain.QueryStatusPendingCDIReview,
		CreatedAt:                 now,
		UpdatedAt:                 now,
	}
}

func buildTimeline(audit *domain.CDIAudit) []domain.TimelineEvent {
	events := make([]domain.TimelineEvent, 0, 5)
	if strings.TrimSpace(audit.Demographics.AdmissionDate) != "" || strings.TrimSpace(audit.EmergencyDepartment.ChiefComplaint) != "" {
		events = append(events, domain.TimelineEvent{
			Stage:   "1. Admission & ED",
			Source:  "Demographics / ED",
			Summary: strings.TrimSpace(fmt.Sprintf("Admitted %s %s | CC: %s | ED Dx: %s", audit.Demographics.AdmissionDate, audit.Demographics.AdmissionTime, audit.EmergencyDepartment.ChiefComplaint, audit.EmergencyDepartment.EDDiagnoses)),
		})
	}
	if strings.TrimSpace(audit.HistoryAndPhysical.AssessmentAndPlan) != "" || strings.TrimSpace(audit.HistoryAndPhysical.HistoryOfPresentIllness) != "" {
		events = append(events, domain.TimelineEvent{
			Stage:   "2. History & Physical",
			Source:  "H&P",
			Summary: truncateText(audit.HistoryAndPhysical.AssessmentAndPlan+" "+audit.HistoryAndPhysical.HistoryOfPresentIllness, 220),
		})
	}
	labsAndRad := strings.TrimSpace(strings.Join([]string{
		audit.LaboratoryResults.CBC,
		audit.LaboratoryResults.CMPOrBMP,
		audit.LaboratoryResults.ABGOrVBG,
		audit.LaboratoryResults.Lactate,
		audit.LaboratoryResults.TroponinOrBNP,
		audit.CardiacRespiratory.EchocardiogramEF,
		audit.RadiologyImaging.XRay,
	}, " | "))
	if labsAndRad != "" {
		events = append(events, domain.TimelineEvent{
			Stage:   "3. Diagnostics & Labs",
			Source:  "Labs / Radiology / Cardiac-Resp",
			Summary: truncateText(labsAndRad, 220),
		})
	}
	if strings.TrimSpace(audit.PhysicianDocs.DailyProgressNotes) != "" || strings.TrimSpace(audit.MedicationsTreatments.Antibiotics) != "" {
		events = append(events, domain.TimelineEvent{
			Stage:   "4. Inpatient Course & Treatment",
			Source:  "Progress Notes / Medications",
			Summary: truncateText(audit.PhysicianDocs.DailyProgressNotes+" | Meds: "+audit.MedicationsTreatments.InpatientMedsAndIndication+" "+audit.MedicationsTreatments.Antibiotics, 220),
		})
	}
	if strings.TrimSpace(audit.Diagnoses.DischargeDiagnoses) != "" || strings.TrimSpace(audit.PhysicianDocs.DischargeSummary) != "" {
		events = append(events, domain.TimelineEvent{
			Stage:   "5. Discharge Summary & Diagnoses",
			Source:  "Discharge Documentation",
			Summary: truncateText(audit.Diagnoses.DischargeDiagnoses+" | "+audit.PhysicianDocs.DischargeSummary, 220),
		})
	}
	return events
}

func buildComparisonNotes(audit *domain.CDIAudit, provider, clinical []domain.ClinicalSourceSnippet) []string {
	notes := make([]string, 0)
	if strings.TrimSpace(audit.Diagnoses.UncertainOrConflictingDiag) != "" {
		notes = append(notes, "Uncertain/Conflicting diagnoses noted: verify FY 2027 Sec. III.C (inpatient uncertain dx coded as established at discharge).")
	}
	if strings.TrimSpace(audit.PhysicianDocs.ConflictingDocumentation) != "" {
		notes = append(notes, "Provider conflicting documentation present: Sec. I.A.19 mandates querying the provider when medical record documentation conflicts.")
	}
	if strings.TrimSpace(audit.Interdisciplinary.NutritionMalnutrition) != "" || strings.TrimSpace(audit.Interdisciplinary.WoundCarePressureUlc) != "" {
		notes = append(notes, "Interdisciplinary findings documented: per FY 2027 Sec. I.B.14, clinician staging/BMI requires an associated provider diagnosis statement.")
	}
	if len(clinical) > 0 && len(provider) == 0 {
		notes = append(notes, "Clinical diagnostics present without structured provider diagnosis entries; per Sec. III.B, abnormal findings are not coded without provider clinical significance.")
	}
	return notes
}

func findAffirmedMatches(snippets []domain.ClinicalSourceSnippet, keywords []string) []domain.EvidenceMatch {
	matches := make([]domain.EvidenceMatch, 0)
	seen := make(map[string]bool)
	for _, kw := range keywords {
		kwTrim := strings.TrimSpace(kw)
		if kwTrim == "" {
			continue
		}
		kwLower := strings.ToLower(kwTrim)
		for _, sn := range snippets {
			if isKeywordAffirmedInText(sn.Text, kwLower) {
				key := kwLower + "::" + sn.Source
				if !seen[key] {
					seen[key] = true
					matches = append(matches, domain.EvidenceMatch{
						Indicator: kwTrim,
						Source:    sn.Source,
						Excerpt:   truncateText(sn.Text, 120),
					})
				}
			}
		}
	}
	return matches
}

func findKeywordMatches(snippets []domain.ClinicalSourceSnippet, keywords []string) []domain.EvidenceMatch {
	matches := make([]domain.EvidenceMatch, 0)
	seen := make(map[string]bool)
	for _, kw := range keywords {
		kwTrim := strings.TrimSpace(kw)
		if kwTrim == "" {
			continue
		}
		kwLower := strings.ToLower(kwTrim)
		for _, sn := range snippets {
			if strings.Contains(strings.ToLower(sn.Text), kwLower) {
				key := kwLower + "::" + sn.Source
				if !seen[key] {
					seen[key] = true
					matches = append(matches, domain.EvidenceMatch{
						Indicator: kwTrim,
						Source:    sn.Source,
						Excerpt:   truncateText(sn.Text, 120),
					})
				}
			}
		}
	}
	return matches
}

func quantitativeMatchesForRule(rule domain.CDIRule, m domain.ClinicalMetrics) []domain.EvidenceMatch {
	out := make([]domain.EvidenceMatch, 0)
	cat := strings.ToLower(rule.ClinicalCategory)
	switch {
	case strings.Contains(cat, "heart failure") && m.HasLVEF:
		out = append(out, domain.EvidenceMatch{
			Indicator: fmt.Sprintf("Quantitative LVEF %.0f%% (%s)", m.LVEFPercent, m.HFPhenotypeHint),
			Source:    "Parsed Echocardiogram",
			Excerpt:   fmt.Sprintf("EF %.0f%%", m.LVEFPercent),
		})
	case strings.Contains(cat, "aki") && m.IsAKIByKDIGO:
		out = append(out, domain.EvidenceMatch{
			Indicator: fmt.Sprintf("KDIGO AKI Threshold Met (Cr %.2f vs baseline %.2f, delta +%.2f)", m.CreatinineCurrent, m.CreatinineBaseline, m.CreatinineDelta),
			Source:    "Parsed Renal Panel",
			Excerpt:   fmt.Sprintf("Creatinine %.2f mg/dL (baseline %.2f)", m.CreatinineCurrent, m.CreatinineBaseline),
		})
	case strings.Contains(cat, "sepsis") && m.HasLactate && m.Lactate >= 2.0:
		out = append(out, domain.EvidenceMatch{
			Indicator: fmt.Sprintf("Elevated Lactate %.2f mmol/L (>= 2.0)", m.Lactate),
			Source:    "Parsed Lactate",
			Excerpt:   fmt.Sprintf("Lactate %.2f mmol/L", m.Lactate),
		})
	case strings.Contains(cat, "respiratory") && m.HasABG && (m.PaO2 > 0 && m.PaO2 < 60 || m.PaCO2 > 50):
		out = append(out, domain.EvidenceMatch{
			Indicator: fmt.Sprintf("ABG Gas Exchange Abnormality (pH %.2f, PaCO2 %.0f, PaO2 %.0f)", m.ABGpH, m.PaCO2, m.PaO2),
			Source:    "Parsed ABG",
			Excerpt:   fmt.Sprintf("pH %.2f / PaCO2 %.0f / PaO2 %.0f", m.ABGpH, m.PaCO2, m.PaO2),
		})
	case strings.Contains(cat, "malnutrition") && (m.HasBMI && m.BMI < 18.5 || m.WeightLossPct >= 5):
		out = append(out, domain.EvidenceMatch{
			Indicator: fmt.Sprintf("Anthropometric Malnutrition Indicator (BMI %.1f, Weight Loss %.1f%%)", m.BMI, m.WeightLossPct),
			Source:    "Parsed Nutrition Assessment",
			Excerpt:   fmt.Sprintf("BMI %.1f, weight loss %.1f%%", m.BMI, m.WeightLossPct),
		})
	case strings.Contains(cat, "hyponatremia") && m.HasSodium && m.Sodium < 135:
		out = append(out, domain.EvidenceMatch{
			Indicator: fmt.Sprintf("Hyponatremia Threshold (Na %.0f mEq/L < 135)", m.Sodium),
			Source:    "Parsed CMP/BMP",
			Excerpt:   fmt.Sprintf("Na %.0f mEq/L", m.Sodium),
		})
	case strings.Contains(cat, "hyperkalemia") && m.HasPotassium && m.Potassium >= 5.5:
		out = append(out, domain.EvidenceMatch{
			Indicator: fmt.Sprintf("Hyperkalemia Threshold (K %.1f mEq/L >= 5.5)", m.Potassium),
			Source:    "Parsed CMP/BMP",
			Excerpt:   fmt.Sprintf("K %.1f mEq/L", m.Potassium),
		})
	}
	return out
}

func quantitativeContradictionsForRule(rule domain.CDIRule, docPresent []string, m domain.ClinicalMetrics) []domain.EvidenceMatch {
	var out []domain.EvidenceMatch
	cat := strings.ToLower(rule.ClinicalCategory)
	joinedDocs := strings.ToLower(strings.Join(docPresent, " "))

	if strings.Contains(cat, "heart failure") && m.HasLVEF {
		if (strings.Contains(joinedDocs, "systolic") || strings.Contains(joinedDocs, "hfref")) && m.LVEFPercent >= 50 {
			out = append(out, domain.EvidenceMatch{
				Indicator: fmt.Sprintf("Documented systolic HF/HFrEF conflicts with preserved LVEF %.0f%%", m.LVEFPercent),
				Source:    "Parsed Echocardiogram",
				Excerpt:   fmt.Sprintf("LVEF %.0f%% (>= 50%%)", m.LVEFPercent),
			})
		}
		if (strings.Contains(joinedDocs, "diastolic") || strings.Contains(joinedDocs, "hfpef")) && m.LVEFPercent <= 40 {
			out = append(out, domain.EvidenceMatch{
				Indicator: fmt.Sprintf("Documented diastolic HF/HFpEF conflicts with reduced LVEF %.0f%%", m.LVEFPercent),
				Source:    "Parsed Echocardiogram",
				Excerpt:   fmt.Sprintf("LVEF %.0f%% (<= 40%%)", m.LVEFPercent),
			})
		}
	}
	if strings.Contains(cat, "malnutrition") && m.HasBMI && m.BMI >= 25 && m.WeightLossPct == 0 {
		out = append(out, domain.EvidenceMatch{
			Indicator: fmt.Sprintf("Documented malnutrition with BMI %.1f (>= 25) and no documented weight loss", m.BMI),
			Source:    "Clinical Validation",
			Excerpt:   fmt.Sprintf("BMI %.1f", m.BMI),
		})
	}
	return out
}

func isOptionClinicallyConsistent(category, optionLower string, isEscape bool, m domain.ClinicalMetrics) bool {
	if isEscape {
		return true
	}
	if strings.Contains(strings.ToLower(category), "heart failure") && m.HasLVEF {
		if m.LVEFPercent >= 50 && strings.Contains(optionLower, "systolic") && !strings.Contains(optionLower, "diastolic") {
			return false
		}
		if m.LVEFPercent <= 40 && strings.Contains(optionLower, "diastolic") && !strings.Contains(optionLower, "systolic") {
			return false
		}
	}
	return true
}

func hasActiveDuplicate(existing []domain.PhysicianQuery, ruleID, clinicalFamily string) bool {
	for _, q := range existing {
		active := q.Status == domain.QueryStatusPendingCDIReview ||
			q.Status == domain.QueryStatusApproved ||
			q.Status == domain.QueryStatusSentToProvider ||
			q.Status == domain.QueryStatusAnswered
		if !active {
			continue
		}
		if q.RuleID == ruleID {
			return true
		}
		if clinicalFamily != "" && strings.EqualFold(q.ClinicalFamily, clinicalFamily) {
			return true
		}
	}
	return false
}

func buildGapDescription(rule domain.CDIRule, triggers []domain.EvidenceMatch) string {
	examples := rule.DocumentationRequired
	if len(examples) > 3 {
		examples = examples[:3]
	}
	src := "chart documentation"
	if len(triggers) > 0 && strings.TrimSpace(triggers[0].Source) != "" {
		src = triggers[0].Source
	}
	if len(examples) == 0 {
		return fmt.Sprintf("%s (%s): Clinical indicators identified in %s; provider documentation evaluated for required specificity.",
			rule.RuleName, rule.GapType, src)
	}
	return fmt.Sprintf("%s (%s): Clinical indicators identified in %s without required specificity/clarification (e.g., %s).",
		rule.RuleName, rule.GapType, src, strings.Join(examples, ", "))
}

func classifyGapDecision(gapType domain.GapType) (string, string) {
	switch gapType {
	case domain.GapSpecificity:
		return "DOCUMENTED_NONSPECIFIC", "QUERY_SPECIFICITY"
	case domain.GapMissingDiagnosis:
		return "CLINICALLY_INDICATED_NOT_DOCUMENTED", "QUERY_DIAGNOSIS_CLARIFICATION"
	case domain.GapCausality:
		return "DOCUMENTED_CLINICALLY_UNCLEAR", "QUERY_CAUSALITY"
	case domain.GapClinicalValidation:
		return "DOCUMENTED_CLINICALLY_UNCLEAR", "QUERY_CLINICAL_VALIDATION"
	case domain.GapConflictingDoc:
		return "DOCUMENTED_CONFLICTING", "QUERY_CONFLICT"
	default:
		return "DOCUMENTED_NONSPECIFIC", "QUERY_SPECIFICITY"
	}
}

func confidenceLabel(score float64) string {
	switch {
	case score >= 0.80:
		return "high"
	case score >= 0.60:
		return "moderate"
	default:
		return "low"
	}
}

func computeConfidence(supportingCount, contradictCount int) float64 {
	score := 0.65 + float64(supportingCount)*0.08 - float64(contradictCount)*0.20
	if score > 0.98 {
		return 0.98
	}
	if score < 0.25 {
		return 0.25
	}
	return score
}

func truncateText(s string, maxLen int) string {
	s = strings.TrimSpace(s)
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

var familySupersededBy = map[string]string{
	"Shock":               "SepticShock",
	"AKI":                 "AKIonCKD",
	"CKD":                 "AKIonCKD",
	"AlteredMentalStatus": "Encephalopathy",
}

func priorityRank(p domain.Priority) int {
	switch p {
	case domain.PriorityCritical:
		return 0
	case domain.PriorityHigh:
		return 1
	case domain.PriorityMedium:
		return 2
	case domain.PriorityLow:
		return 3
	default:
		return 4
	}
}
