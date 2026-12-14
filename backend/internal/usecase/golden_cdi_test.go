package usecase

import (
	"strings"
	"testing"

	"github.com/otbeta/cdi-platform/internal/domain"
)

func TestGoldenChartsAccuracyAndOneToOneAlignment(t *testing.T) {
	t.Run("sepsis_aki_and_anemia_metrics_extraction", func(t *testing.T) {
		audit := &domain.CDIAudit{
			ID: "aud_g1",
			Demographics: domain.PatientDemographics{
				EncounterID:   "ENC-G1",
				AdmissionDate: "2026-12-01",
				PatientStatus: "Inpatient",
			},
			LaboratoryResults: domain.LaboratoryResultsSection{
				CBC:         "WBC 16.4, Hgb 8.1 g/dL (baseline 11.4), Platelets 112",
				CMPOrBMP:    "Creatinine 2.6 mg/dL (baseline 1.2)",
				Lactate:     "Lactate 3.4 mmol/L",
				Coagulation: "INR 1.65",
			},
		}
		m := ExtractClinicalMetrics(audit)
		if !m.HasWBC || m.WBC != 16.4 {
			t.Fatalf("expected WBC 16.4, got %+v", m)
		}
		if !m.HasHgb || m.Hgb != 8.1 || m.HgbBaseline != 11.4 {
			t.Fatalf("expected Hgb 8.1 (baseline 11.4), got %+v", m)
		}
		if !m.HasPlatelets || m.Platelets != 112 {
			t.Fatalf("expected Platelets 112, got %+v", m)
		}
		if !m.HasINR || m.INR != 1.65 {
			t.Fatalf("expected INR 1.65, got %+v", m)
		}
		if !m.IsAKIByKDIGO {
			t.Fatalf("expected KDIGO AKI true")
		}
	})

	t.Run("one_to_one_alignment_with_section14_and_observation_uncertainty", func(t *testing.T) {
		audit := &domain.CDIAudit{
			ID: "aud_g2",
			Demographics: domain.PatientDemographics{
				EncounterID:   "ENC-G2",
				PatientStatus: "Observation",
			},
			Diagnoses: domain.DiagnosesSection{
				UncertainOrConflictingDiag: "Possible community-acquired pneumonia",
			},
		}
		evals := []domain.RuleEvaluationResult{
			{
				RuleID:           "RENAL_AKI_001",
				RuleName:         "Acute Kidney Injury Clinical Validation",
				Outcome:          domain.OutcomeQueryCandidate,
				DocumentationGap: "AKI detected via Labs without required acute kidney injury documentation.",
			},
		}
		codingIssues := []domain.CodingValidationIssue{
			{
				Code:    "SEC_IB14_CLINICIAN_EXCEPTION_BOUNDARY",
				Message: "Dietitian malnutrition documentation exists without an explicit provider malnutrition diagnosis.",
			},
		}
		metrics := domain.ClinicalMetrics{
			IsAKIByKDIGO:       true,
			CreatinineCurrent:  2.4,
			CreatinineBaseline: 1.2,
			CreatinineDelta:    1.2,
		}

		clars, stmts := buildClarificationAndQueryPairs(audit, evals, codingIssues, nil, metrics)
		if len(clars) != 3 || len(stmts) != 3 {
			t.Fatalf("expected strict 1-to-1 count of 3, got %d clarifications and %d queries", len(clars), len(stmts))
		}
		if !strings.Contains(clars[0], "Creatinine 2.40") || !strings.Contains(stmts[0], "Creatinine 2.40") {
			t.Fatalf("expected quantitative biomarker in first pair, got clar=%q stmt=%q", clars[0], stmts[0])
		}
		if !strings.Contains(clars[2], "Sec. IV.H") {
			t.Fatalf("expected Observation uncertainty finding, got %q", clars[2])
		}
	})

	t.Run("negated_and_ruled_out_terms_do_not_trigger", func(t *testing.T) {
		if isKeywordAffirmedInText("No evidence of sepsis. AKI ruled out. Heart failure absent.", "sepsis") {
			t.Fatalf("expected negated sepsis to be ignored")
		}
		if isKeywordAffirmedInText("No evidence of sepsis. AKI ruled out. Heart failure absent.", "aki") {
			t.Fatalf("expected ruled out aki to be ignored")
		}
		if isKeywordAffirmedInText("No evidence of sepsis. AKI ruled out. Heart failure absent.", "heart failure") {
			t.Fatalf("expected absent heart failure to be ignored")
		}
	})

	t.Run("decision_contract_and_evidence_first_language", func(t *testing.T) {
		engine := NewCDIEngine(NewComplianceFirewall())
		audit := &domain.CDIAudit{
			ID: "aud_g3",
			HistoryAndPhysical: domain.HistoryAndPhysicalSection{
				AssessmentAndPlan: "Heart failure.",
			},
			CardiacRespiratory: domain.CardiacRespiratoryDiagnosticsSection{
				EchocardiogramEF: "LVEF 30%",
			},
		}
		rules := []domain.CDIRule{
			{
				ID:                    "rul_hf",
				RuleID:                "HF_SPECIFICITY_001",
				RuleName:              "Heart Failure Acuity and Type Specificity",
				ClinicalCategory:      "Heart Failure",
				ClinicalFamily:        "HeartFailure",
				TriggerKeywords:       []string{"heart failure"},
				RequiredIndicators:    []string{"lvef"},
				DocumentationRequired: []string{"acute systolic", "chronic systolic"},
				QueryThreshold:        1,
				GapType:               domain.GapSpecificity,
				QueryType:             domain.QueryTypeMultipleChoice,
				AllowedResponses:      []string{"Acute systolic heart failure", "Chronic systolic heart failure"},
				Active:                true,
			},
		}
		res := engine.RunPipeline(audit, rules, nil)
		if res.EngineVersion != "CDI_RULES_FY2027_1.0" || res.GuidelineVersion != "FY2027" {
			t.Fatalf("expected versioned engine metadata, got %s / %s", res.EngineVersion, res.GuidelineVersion)
		}
		if len(res.Evaluations) != 1 {
			t.Fatalf("expected 1 evaluation, got %d", len(res.Evaluations))
		}
		ev := res.Evaluations[0]
		if ev.DocumentationState != "DOCUMENTED_NONSPECIFIC" || ev.QueryDecisionType != "QUERY_SPECIFICITY" {
			t.Fatalf("unexpected decision contract: state=%s type=%s", ev.DocumentationState, ev.QueryDecisionType)
		}
		if len(ev.AuditTrace) < 4 {
			t.Fatalf("expected audit trace entries, got %+v", ev.AuditTrace)
		}
		if strings.Contains(ev.DocumentationGap, "detected via") {
			t.Fatalf("expected evidence-first language without 'detected via', got %q", ev.DocumentationGap)
		}
	})

	t.Run("specificity_requires_provider_docs_and_consolidation_suppresses_shock", func(t *testing.T) {
		engine := NewCDIEngine(NewComplianceFirewall())
		audit := &domain.CDIAudit{
			ID: "aud_g4",
			Interdisciplinary: domain.InterdisciplinarySection{
				NutritionMalnutrition: "Heart failure noted in dietary screen.",
			},
			PhysicianDocs: domain.PhysicianDocumentationSection{
				DailyProgressNotes: "Patient in septic shock on norepinephrine.",
			},
			LaboratoryResults: domain.LaboratoryResultsSection{
				Lactate: "Lactate 4.2 mmol/L",
			},
		}
		rules := []domain.CDIRule{
			{
				ID:                    "rul_hf",
				RuleID:                "HF_SPECIFICITY_001",
				RuleName:              "Heart Failure Acuity and Type Specificity",
				ClinicalCategory:      "Heart Failure",
				ClinicalFamily:        "HeartFailure",
				TriggerKeywords:       []string{"heart failure"},
				RequiredIndicators:    []string{"lvef"},
				DocumentationRequired: []string{"acute systolic"},
				QueryThreshold:        1,
				GapType:               domain.GapSpecificity,
				QueryType:             domain.QueryTypeMultipleChoice,
				Active:                true,
			},
			{
				ID:                    "rul_septic_shock",
				RuleID:                "INF_SEPTICSHOCK_001",
				RuleName:              "Septic Shock Clinical Validation",
				ClinicalCategory:      "Septic Shock",
				ClinicalFamily:        "SepticShock",
				TriggerKeywords:       []string{"septic shock"},
				RequiredIndicators:    []string{"lactate", "norepinephrine"},
				DocumentationRequired: []string{"septic shock due to"},
				QueryThreshold:        1,
				GapType:               domain.GapClinicalValidation,
				Priority:              domain.PriorityCritical,
				QueryType:             domain.QueryTypeMultipleChoice,
				Active:                true,
			},
			{
				ID:                    "rul_shock",
				RuleID:                "CV_SHOCK_001",
				RuleName:              "Shock Type & Etiology Specificity",
				ClinicalCategory:      "Shock",
				ClinicalFamily:        "Shock",
				TriggerKeywords:       []string{"shock"},
				RequiredIndicators:    []string{"lactate"},
				DocumentationRequired: []string{"cardiogenic shock"},
				QueryThreshold:        1,
				GapType:               domain.GapSpecificity,
				Priority:              domain.PriorityHigh,
				QueryType:             domain.QueryTypeMultipleChoice,
				Active:                true,
			},
		}
		res := engine.RunPipeline(audit, rules, nil)
		for _, ev := range res.Evaluations {
			if ev.RuleID == "HF_SPECIFICITY_001" {
				t.Fatalf("expected HF_SPECIFICITY_001 to not trigger from interdisciplinary-only mention")
			}
			if ev.RuleID == "CV_SHOCK_001" && ev.Outcome != domain.OutcomeSuppressed {
				t.Fatalf("expected CV_SHOCK_001 to be suppressed by SepticShock, got %s", ev.Outcome)
			}
		}
	})

	t.Run("quantitative_hf_contradiction_routes_to_manual_review_and_electrolytes_parsed", func(t *testing.T) {
		engine := NewCDIEngine(NewComplianceFirewall())
		audit := &domain.CDIAudit{
			ID: "aud_g5",
			HistoryAndPhysical: domain.HistoryAndPhysicalSection{
				AssessmentAndPlan: "Acute systolic heart failure.",
			},
			CardiacRespiratory: domain.CardiacRespiratoryDiagnosticsSection{
				EchocardiogramEF: "LVEF 60%",
			},
			LaboratoryResults: domain.LaboratoryResultsSection{
				CMPOrBMP: "Na 124 mEq/L, K 5.9 mEq/L",
			},
		}
		m := ExtractClinicalMetrics(audit)
		if !m.HasSodium || m.Sodium != 124 || !m.HasPotassium || m.Potassium != 5.9 {
			t.Fatalf("expected Na 124 and K 5.9, got %+v", m)
		}
		rules := []domain.CDIRule{
			{
				ID:                    "rul_hf",
				RuleID:                "HF_SPECIFICITY_001",
				RuleName:              "Heart Failure Acuity and Type Specificity",
				ClinicalCategory:      "Heart Failure",
				ClinicalFamily:        "HeartFailure",
				TriggerKeywords:       []string{"heart failure"},
				RequiredIndicators:    []string{"lvef"},
				DocumentationRequired: []string{"acute systolic"},
				QueryThreshold:        1,
				GapType:               domain.GapSpecificity,
				QueryType:             domain.QueryTypeMultipleChoice,
				Active:                true,
			},
		}
		res := engine.RunPipeline(audit, rules, nil)
		if len(res.Evaluations) != 1 || res.Evaluations[0].Outcome != domain.OutcomeManualReview {
			t.Fatalf("expected OutcomeManualReview for systolic HF with LVEF 60%%, got %+v", res.Evaluations)
		}
	})

	t.Run("physiologic_bounds_and_severe_electrolyte_lab_trigger_and_answered_query", func(t *testing.T) {
		audit := &domain.CDIAudit{
			ID: "aud_g6",
			LaboratoryResults: domain.LaboratoryResultsSection{
				CMPOrBMP: "Na 124 mEq/L, K check in 1 hour", // K=1 is out of physiologic range [1.5..9.5]
			},
		}
		m := ExtractClinicalMetrics(audit)
		if !m.HasSodium || m.Sodium != 124 {
			t.Fatalf("expected Na 124, got %+v", m)
		}
		if m.HasPotassium {
			t.Fatalf("expected out-of-range K=1 to be ignored, got %+v", m)
		}

		engine := NewCDIEngine(NewComplianceFirewall())
		rules := []domain.CDIRule{
			{
				ID:                    "rul_hyponatremia",
				RuleID:                "RENAL_HYPONATREMIA_001",
				RuleName:              "Hyponatremia Clinical Significance & Etiology",
				ClinicalCategory:      "Hyponatremia",
				ClinicalFamily:        "Electrolytes",
				TriggerKeywords:       []string{"hyponatremia"},
				RequiredIndicators:    []string{"sodium"},
				DocumentationRequired: []string{"hyponatremia"},
				QueryThreshold:        1,
				GapType:               domain.GapMissingDiagnosis,
				QueryType:             domain.QueryTypeMultipleChoice,
				Active:                true,
			},
		}
		res := engine.RunPipeline(audit, rules, nil)
		if len(res.Evaluations) != 1 || res.Evaluations[0].Outcome != domain.OutcomeQueryCandidate {
			t.Fatalf("expected RENAL_HYPONATREMIA_001 to trigger from Na 124, got %+v", res.Evaluations)
		}

		answered := []domain.PhysicianQuery{
			{
				ID:               "qry_ans",
				RuleID:           "RENAL_HYPONATREMIA_001",
				Status:           domain.QueryStatusAnswered,
				ProviderResponse: "SIADH confirmed",
			},
		}
		clars, _ := buildClarificationAndQueryPairs(audit, res.Evaluations, nil, answered, m)
		if len(clars) != 1 || !strings.Contains(clars[0], "No documentation discrepancies") {
			t.Fatalf("expected answered query to suppress repeat clarification, got %+v", clars)
		}
	})
}
