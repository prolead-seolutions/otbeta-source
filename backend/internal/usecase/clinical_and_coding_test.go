package usecase

import (
	"strings"
	"testing"

	"github.com/otbeta/cdi-platform/internal/domain"
)

func TestRedactSafeHarborPHI_ExtendedIdentifiers(t *testing.T) {
	raw := "Patient: Jane Doe, Age: 92, DOB: 04/12/1934, MRN: MRN-88421, Admitted on: 10/03/2026, " +
		"Address: 742 Evergreen Terrace Street, Boston, MA 02115, Phone: (617) 555-0199, " +
		"Email: jane.doe@example.org, SSN: 123-45-6789, Portal: https://ehr.example.org/chart/1, IP: 10.24.8.12."

	redacted, count := RedactSafeHarborPHI(raw)
	if count < 9 {
		t.Fatalf("expected at least 9 redacted PHI entities, got %d; output=%s", count, redacted)
	}
	for _, forbidden := range []string{"Jane Doe", "04/12/1934", "MRN-88421", "10/03/2026", "742 Evergreen", "02115", "555-0199", "jane.doe@example.org", "123-45-6789", "https://ehr.example.org", "10.24.8.12"} {
		if strings.Contains(redacted, forbidden) {
			t.Errorf("expected %q to be redacted, got: %s", forbidden, redacted)
		}
	}
}

func TestExtractClinicalMetrics_SerialCreatinineTrend(t *testing.T) {
	audit := &domain.CDIAudit{
		LaboratoryResults: domain.LaboratoryResultsSection{
			CMPOrBMP:           "Creatinine 0.9 mg/dL on admission",
			OtherLabsAndTrends: "Repeat creatinine 1.7 mg/dL on hospital day 2",
		},
	}

	metrics := ExtractClinicalMetrics(audit)
	if !metrics.HasCreatinine {
		t.Fatalf("expected HasCreatinine=true")
	}
	if metrics.CreatinineBaseline != 0.9 || metrics.CreatinineCurrent != 1.7 {
		t.Fatalf("expected baseline 0.9 and current 1.7, got baseline=%.2f current=%.2f", metrics.CreatinineBaseline, metrics.CreatinineCurrent)
	}
	if !metrics.IsAKIByKDIGO {
		t.Fatalf("expected IsAKIByKDIGO=true for Cr jump 0.9 -> 1.7")
	}
}

func TestCodingValidator_FY2027SequencingAndPOA(t *testing.T) {
	validator := NewCodingValidator()
	audit := &domain.CDIAudit{
		CodingAudit: domain.CodingAndDRGAuditSection{
			ProposedPrincipalICD10CM: "R65.20 - Severe sepsis without septic shock",
			SecondaryICD10AndPOA: []domain.DiagnosisEntry{
				{Code: "I10", POA: domain.POAYes},
				{Code: "I50.23", POA: ""},
				{Code: "N18.30", POA: domain.POAYes},
			},
		},
	}

	report := validator.ValidateAuditCoding(audit)
	if report.Valid {
		t.Fatalf("expected invalid coding validation report for R65.20 principal and missing POA")
	}
	var hasSepsisErr, hasPOAErr, hasHTNLinkErr bool
	for _, issue := range report.Issues {
		switch issue.Code {
		case "PRINCIPAL_SEPSIS_SEQUENCING_ERROR":
			hasSepsisErr = true
		case "MISSING_POA_INDICATOR":
			hasPOAErr = true
		case "HTN_COMBINATION_I13_REQUIRED":
			hasHTNLinkErr = true
		}
	}
	if !hasSepsisErr || !hasPOAErr || !hasHTNLinkErr {
		t.Fatalf("expected sepsis, POA, and I13 combination issues; got %+v", report.Issues)
	}
}

func TestCodingValidator_Excludes1AndOutpatientUncertain(t *testing.T) {
	validator := NewCodingValidator()
	audit := &domain.CDIAudit{
		Demographics: domain.PatientDemographics{
			PatientStatus: "Observation",
		},
		Diagnoses: domain.DiagnosesSection{
			UncertainOrConflictingDiag: "Probable community-acquired pneumonia",
		},
		Interdisciplinary: domain.InterdisciplinarySection{
			WoundCarePressureUlc:  "Sacral pressure injury stage 3",
			NutritionMalnutrition: "BMI 34.2",
		},
		CodingAudit: domain.CodingAndDRGAuditSection{
			ProposedPrincipalICD10CM: "E10.9",
			SecondaryICD10AndPOA: []domain.DiagnosisEntry{
				{Code: "E11.9", POA: domain.POAYes},
			},
		},
	}

	report := validator.ValidateAuditCoding(audit)
	if report.Valid {
		t.Fatalf("expected invalid report for Excludes1 E10+E11 and Observation uncertain dx")
	}

	found := map[string]bool{}
	for _, iss := range report.Issues {
		found[iss.Code] = true
	}
	for _, expected := range []string{
		"EXCLUDES1_DM_TYPE1_TYPE2_ERROR",
		"OUTPATIENT_UNCERTAIN_DX_ERROR",
		"SEC_IB14_PRESSURE_ULCER_BOUNDARY",
		"SEC_IB14_BMI_DIAGNOSIS_BOUNDARY",
	} {
		if !found[expected] {
			t.Errorf("expected coding validation issue %s, got %+v", expected, report.Issues)
		}
	}
}

func TestCodingValidator_SpecialtyChaptersAndMinorExceptions(t *testing.T) {
	validator := NewCodingValidator()
	audit := &domain.CDIAudit{
		CodingAudit: domain.CodingAndDRGAuditSection{
			ProposedPrincipalICD10CM: "T45.515A",
			SecondaryICD10AndPOA: []domain.DiagnosisEntry{
				{Code: "O80", POA: domain.POAYes},
				{Code: "Z38.00", POA: domain.POAYes},
				{Code: "R29.701", POA: domain.POAYes},
				{Code: "Y90.6", POA: domain.POAYes},
			},
		},
	}

	report := validator.ValidateAuditCoding(audit)
	if report.Valid {
		t.Fatalf("expected invalid coding validation report for adverse effect principal, Z38 secondary, and missing Z37")
	}
	found := map[string]bool{}
	for _, iss := range report.Issues {
		found[iss.Code] = true
	}
	for _, expected := range []string{
		"ADVERSE_EFFECT_SEQUENCING_ERROR",
		"OB_OUTCOME_Z37_ERROR",
		"OB_WEEKS_GESTATION_Z3A_WARNING",
		"PERINATAL_Z38_PRINCIPAL_ERROR",
		"SEC_IB14_COMA_NIHSS_LINKAGE_WARNING",
		"SEC_IB14_BLOOD_ALCOHOL_LINKAGE_WARNING",
	} {
		if !found[expected] {
			t.Errorf("expected coding validation issue %s, got %+v", expected, report.Issues)
		}
	}
}
