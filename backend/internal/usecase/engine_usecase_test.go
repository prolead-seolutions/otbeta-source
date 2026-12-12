package usecase

import (
	"testing"

	"github.com/otbeta/cdi-platform/internal/domain"
)

func TestComplianceFirewallBlocksLeadingAndReimbursementLanguage(t *testing.T) {
	fw := NewComplianceFirewall()

	badQuery := domain.PhysicianQuery{
		AuditID:                   "aud_1",
		RuleID:                    "HF_SPECIFICITY_001",
		ClinicalEvidenceAndSource: "[Echocardiogram] EF 30%",
		NonleadingQueryText:       "Please confirm the patient has acute systolic heart failure to capture MCC and increase DRG weight.",
		QueryType:                 domain.QueryTypeMultipleChoice,
		Options: []domain.QueryOption{
			{Label: "Acute systolic heart failure"},
		},
	}

	res := fw.CheckQuery(badQuery, nil, nil)
	if res.Passed {
		t.Fatalf("expected compliance firewall to block leading/reimbursement/missing-escape query")
	}

	codes := make(map[string]bool)
	for _, v := range res.Violations {
		codes[v.Code] = true
	}
	for _, expected := range []string{"LEADING_QUERY_DETECTED", "REIMBURSEMENT_LANGUAGE_DETECTED", "MISSING_ESCAPE_OPTIONS"} {
		if !codes[expected] {
			t.Errorf("expected violation %s, got %+v", expected, res.Violations)
		}
	}
}

func TestComplianceFirewallPassesCompliantQuery(t *testing.T) {
	fw := NewComplianceFirewall()

	goodQuery := domain.PhysicianQuery{
		AuditID:                   "aud_1",
		RuleID:                    "HF_SPECIFICITY_001",
		ClinicalEvidenceAndSource: "[Echocardiogram] LVEF 32%; [Labs] BNP 1,450 pg/mL; [Meds] IV furosemide",
		NonleadingQueryText:       "Heart failure is documented alongside LVEF 32%, BNP 1,450 pg/mL, and IV furosemide therapy. Please clarify the acuity and type of heart failure if clinically applicable.",
		QueryType:                 domain.QueryTypeMultipleChoice,
		Options: []domain.QueryOption{
			{Label: "Acute systolic heart failure"},
			{Label: "Acute on chronic systolic heart failure"},
			{Label: "Other (please specify)", IsEscapeOption: true},
			{Label: "Clinically unable to determine", IsEscapeOption: true},
		},
	}

	res := fw.CheckQuery(goodQuery, nil, nil)
	if !res.Passed || res.FirewallDecision != domain.FirewallPass {
		t.Fatalf("expected compliant query to pass, got %+v", res)
	}
}

func TestEngineHeartFailureSpecificityAndCompleteDoc(t *testing.T) {
	engine := NewCDIEngine(NewComplianceFirewall())
	rules := []domain.CDIRule{
		{
			RuleID:                  "HF_SPECIFICITY_001",
			RuleName:                "Heart Failure Acuity and Type Specificity",
			RuleLayer:               domain.RuleLayerDiseaseSpecific,
			ClinicalCategory:        "Heart Failure",
			TriggerKeywords:         []string{"heart failure", "CHF"},
			RequiredIndicators:      []string{"BNP", "EF", "furosemide", "lasix"},
			ContradictoryIndicators: []string{"no heart failure", "ruled out heart failure"},
			DocumentationRequired:   []string{"acute systolic", "acute on chronic systolic", "acute diastolic", "chronic diastolic", "HFrEF", "HFpEF"},
			QueryThreshold:          1,
			GapType:                 domain.GapSpecificity,
			QueryType:               domain.QueryTypeMultipleChoice,
			AllowedResponses:        []string{"Acute systolic heart failure", "Acute on chronic systolic heart failure", "Chronic systolic heart failure", "Other (please specify)", "Clinically unable to determine"},
			QueryTemplate:           "Heart failure is documented with clinical indicators ({{EVIDENCE}}). Could you clarify the acuity and type of heart failure?",
			HumanReviewRequired:     true,
			Priority:                domain.PriorityHigh,
			RuleVersion:             "1.0.0",
			GuidelineSource:         "FY 2027 ICD-10-CM Sec. I.B.2 & I.C.9.a",
			EffectiveDate:           "2026-10-01",
			Active:                  true,
		},
	}

	incompleteAudit := &domain.CDIAudit{
		ID: "aud_incomplete",
		Diagnoses: domain.DiagnosesSection{
			PrincipalDiagnosis: "Heart failure",
		},
		LaboratoryResults: domain.LaboratoryResultsSection{
			TroponinOrBNP: "BNP 1620 pg/mL",
		},
		CardiacRespiratory: domain.CardiacRespiratoryDiagnosticsSection{
			EchocardiogramEF: "EF 30%",
		},
	}

	res := engine.RunPipeline(incompleteAudit, rules, nil)
	if len(res.Evaluations) != 1 || res.Evaluations[0].Outcome != domain.OutcomeQueryCandidate {
		t.Fatalf("expected QUERY_CANDIDATE for incomplete HF chart, got %+v", res.Evaluations)
	}
	if len(res.GeneratedQueries) != 1 || res.GeneratedQueries[0].Status != domain.QueryStatusPendingCDIReview {
		t.Fatalf("expected generated query pending CDI review, got %+v", res.GeneratedQueries)
	}

	completeAudit := &domain.CDIAudit{
		ID: "aud_complete",
		Diagnoses: domain.DiagnosesSection{
			PrincipalDiagnosis: "Acute on chronic systolic heart failure",
		},
		LaboratoryResults: domain.LaboratoryResultsSection{
			TroponinOrBNP: "BNP 1620 pg/mL",
		},
	}

	resComplete := engine.RunPipeline(completeAudit, rules, nil)
	if len(resComplete.Evaluations) != 1 || resComplete.Evaluations[0].Outcome != domain.OutcomeNoQuery {
		t.Fatalf("expected NO_QUERY when specificity already documented, got %+v", resComplete.Evaluations)
	}
}

func TestQuantitativeParserNegationAndFamilySuppression(t *testing.T) {
	engine := NewCDIEngine(NewComplianceFirewall())

	audit := &domain.CDIAudit{
		ID: "aud_quant_1",
		Diagnoses: domain.DiagnosesSection{
			PrincipalDiagnosis: "No evidence of pneumonia. Rule out sepsis.",
			SecondaryDiagnoses: "Heart failure",
		},
		LaboratoryResults: domain.LaboratoryResultsSection{
			CMPOrBMP:      "Creatinine 2.4 mg/dL (baseline 1.2)",
			Lactate:       "Lactate 3.4 mmol/L",
			TroponinOrBNP: "BNP 1550 pg/mL",
		},
		CardiacRespiratory: domain.CardiacRespiratoryDiagnosticsSection{
			EchocardiogramEF: "TTE LVEF 32%",
		},
	}

	metrics := ExtractClinicalMetrics(audit)
	if !metrics.HasLVEF || metrics.LVEFPercent != 32 {
		t.Errorf("expected LVEF 32%%, got %+v", metrics)
	}
	if !metrics.IsAKIByKDIGO || metrics.CreatinineDelta < 1.1 {
		t.Errorf("expected KDIGO AKI detected, got %+v", metrics)
	}
	if !metrics.HasLactate || metrics.Lactate != 3.4 {
		t.Errorf("expected Lactate 3.4, got %+v", metrics)
	}

	// Negated trigger ("No evidence of pneumonia") must not fire RESP_PNA_001
	rules := []domain.CDIRule{
		{
			RuleID:           "RESP_PNA_001",
			RuleName:         "Pneumonia",
			ClinicalCategory: "Pneumonia",
			ClinicalFamily:   "Pneumonia",
			TriggerKeywords:  []string{"pneumonia"},
			QueryThreshold:   1,
			QueryType:        domain.QueryTypeMultipleChoice,
			AllowedResponses: []string{"Bacterial pneumonia", "Other (please specify)", "Clinically unable to determine"},
			Active:           true,
		},
		{
			RuleID:           "SEPSIS_UROSEPSIS_001",
			RuleName:         "Urosepsis",
			ClinicalCategory: "Sepsis",
			ClinicalFamily:   "Sepsis",
			TriggerKeywords:  []string{"heart failure"}, // simulate overlapping family check cleanly below
			QueryThreshold:   1,
			QueryType:        domain.QueryTypeMultipleChoice,
			AllowedResponses: []string{"Sepsis", "Other (please specify)", "Clinically unable to determine"},
			Active:           true,
		},
	}

	existingSameFamily := []domain.PhysicianQuery{
		{ID: "qry_existing", RuleID: "SEPSIS_ORGANDYS_001", ClinicalFamily: "Sepsis", Status: domain.QueryStatusPendingCDIReview},
	}

	res := engine.RunPipeline(audit, rules, existingSameFamily)
	for _, ev := range res.Evaluations {
		if ev.RuleID == "RESP_PNA_001" {
			t.Fatalf("expected negated pneumonia trigger not to fire, got %+v", ev)
		}
		if ev.RuleID == "SEPSIS_UROSEPSIS_001" && ev.Outcome != domain.OutcomeSuppressed {
			t.Fatalf("expected Sepsis family query to be suppressed by existing open Sepsis query, got %s", ev.Outcome)
		}
	}
}

func TestCodingValidatorFY2027Rules(t *testing.T) {
	v := NewCodingValidator()
	audit := &domain.CDIAudit{
		ID: "aud_coding_err",
		Interdisciplinary: domain.InterdisciplinarySection{
			NutritionMalnutrition: "Severe malnutrition on RD consult",
		},
		CodingAudit: domain.CodingAndDRGAuditSection{
			ProposedPrincipalICD10CM: "R65.20",
			SecondaryICD10AndPOA: []domain.DiagnosisEntry{
				{Code: "I10", Description: "Essential HTN", POA: "Y"},
				{Code: "I50.23", Description: "Acute on chronic systolic HF", POA: ""},
				{Code: "N18.4", Description: "CKD stage 4", POA: "Y"},
				{Code: "N18.6", Description: "ESRD", POA: "Y"},
			},
		},
	}

	report := v.ValidateAuditCoding(audit)
	if report.Valid {
		t.Fatalf("expected coding report to fail validation for R65.20 principal, I10+I50+N18, N18.4+N18.6, and missing POA")
	}

	gotCodes := make(map[string]bool)
	for _, iss := range report.Issues {
		gotCodes[iss.Code] = true
	}
	for _, expected := range []string{
		"PRINCIPAL_SEPSIS_SEQUENCING_ERROR",
		"MISSING_POA_INDICATOR",
		"HTN_COMBINATION_I13_REQUIRED",
		"CKD_ESRD_SUPERSEDE_ERROR",
		"SEC_IB14_CLINICIAN_EXCEPTION_BOUNDARY",
	} {
		if !gotCodes[expected] {
			t.Errorf("expected coding validation issue %s, got %+v", expected, report.Issues)
		}
	}
}
