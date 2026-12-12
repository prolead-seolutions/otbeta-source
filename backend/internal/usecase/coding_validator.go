package usecase

import (
	"fmt"
	"strings"
	"time"

	"github.com/otbeta/cdi-platform/internal/domain"
)

// CodingValidator checks Section 14 ICD-10-CM code selections against FY 2027 Official Guidelines.
type CodingValidator struct{}

func NewCodingValidator() *CodingValidator {
	return &CodingValidator{}
}

// ValidateAuditCoding evaluates proposed principal/secondary codes, POA indicators, and Sec. I.B.14 boundaries.
func (v *CodingValidator) ValidateAuditCoding(audit *domain.CDIAudit) domain.CodingValidationReport {
	issues := make([]domain.CodingValidationIssue, 0)
	suggestions := make([]string, 0)
	if audit == nil {
		return domain.CodingValidationReport{Valid: true, CheckedAt: time.Now().UTC()}
	}

	principal := strings.ToUpper(strings.TrimSpace(audit.CodingAudit.ProposedPrincipalICD10CM))
	// Extract leading ICD-10 code token if user entered e.g. "I50.23 - Acute on chronic systolic HF"
	principalCode := extractCodeToken(principal)

	// 1. Sec. I.C.1.d.2-3: R65.2* and T81.12 cannot be assigned as principal diagnosis
	if strings.HasPrefix(principalCode, "R65.2") || strings.HasPrefix(principalCode, "T81.12") {
		issues = append(issues, domain.CodingValidationIssue{
			Code:             "PRINCIPAL_SEPSIS_SEQUENCING_ERROR",
			Severity:         domain.CodingSeverityError,
			GuidelineSection: "FY 2027 ICD-10-CM Sec. I.C.1.d.2-3 (p. 24)",
			Message:          "Subcategory R65.2 (Severe sepsis) and T81.12 (Postprocedural septic shock) can never be assigned as Principal Diagnosis; sequence the underlying systemic infection first.",
			AffectedCodes:    []string{principalCode},
		})
	}

	// 2. Sec. I.B.7: B95-B97 bacterial/viral agents are secondary codes only
	if strings.HasPrefix(principalCode, "B95") || strings.HasPrefix(principalCode, "B96") || strings.HasPrefix(principalCode, "B97") {
		issues = append(issues, domain.CodingValidationIssue{
			Code:             "PRINCIPAL_ORGANISM_CODE_ERROR",
			Severity:         domain.CodingSeverityError,
			GuidelineSection: "FY 2027 ICD-10-CM Sec. I.B.7 (p. 13)",
			Message:          "Categories B95-B97 identify causal organisms as secondary codes ('Use additional code') and should not replace the localized/systemic infection as principal.",
			AffectedCodes:    []string{principalCode},
		})
	}

	// 3. Sec. II.A: Chapter 18 symptom/sign codes (R00-R99) prohibited as principal when definitive dx exists
	if strings.HasPrefix(principalCode, "R") && !strings.HasPrefix(principalCode, "R65") && len(audit.CodingAudit.SecondaryICD10AndPOA) > 0 {
		issues = append(issues, domain.CodingValidationIssue{
			Code:             "SYMPTOM_AS_PRINCIPAL_WARNING",
			Severity:         domain.CodingSeverityWarning,
			GuidelineSection: "FY 2027 ICD-10-CM Sec. II.A (p. 108)",
			Message:          "Chapter 18 sign/symptom code selected as Principal Diagnosis while secondary diagnoses exist; ensure no related definitive diagnosis was established.",
			AffectedCodes:    []string{principalCode},
		})
	}

	// Track secondary codes for tabular/Excludes1/linkage checks
	allCodes := make([]string, 0, len(audit.CodingAudit.SecondaryICD10AndPOA)+1)
	if principalCode != "" {
		allCodes = append(allCodes, principalCode)
	}
	hasI10 := strings.HasPrefix(principalCode, "I10")
	hasI50 := strings.HasPrefix(principalCode, "I50")
	hasN18Stage := isCKDStageCode(principalCode)
	hasN186 := strings.HasPrefix(principalCode, "N18.6")

	for _, entry := range audit.CodingAudit.SecondaryICD10AndPOA {
		c := extractCodeToken(strings.ToUpper(strings.TrimSpace(entry.Code)))
		if c == "" {
			continue
		}
		allCodes = append(allCodes, c)

		// Appendix I: POA indicator check
		poa := strings.ToUpper(strings.TrimSpace(string(entry.POA)))
		if poa != "Y" && poa != "N" && poa != "U" && poa != "W" && poa != "E" {
			issues = append(issues, domain.CodingValidationIssue{
				Code:             "MISSING_POA_INDICATOR",
				Severity:         domain.CodingSeverityError,
				GuidelineSection: "FY 2027 ICD-10-CM Appendix I (p. 116)",
				Message:          fmt.Sprintf("Secondary code %s is missing a valid Present on Admission (POA) indicator (Y, N, U, W, or E).", c),
				AffectedCodes:    []string{c},
			})
		}

		// Sec. I.A.5: 7th character check for S/T injury/poisoning/complication and M80 codes
		if (strings.HasPrefix(c, "S") || strings.HasPrefix(c, "T") || strings.HasPrefix(c, "M80")) && len(strings.ReplaceAll(c, ".", "")) < 7 {
			issues = append(issues, domain.CodingValidationIssue{
				Code:             "MISSING_7TH_CHARACTER",
				Severity:         domain.CodingSeverityWarning,
				GuidelineSection: "FY 2027 ICD-10-CM Sec. I.A.4-5 & I.B.2 (pp. 7-8, 12)",
				Message:          fmt.Sprintf("Code %s appears shorter than 7 characters; verify Tabular List for required 7th character (using 'X' placeholders if needed).", c),
				AffectedCodes:    []string{c},
			})
		}

		if strings.HasPrefix(c, "I10") {
			hasI10 = true
		}
		if strings.HasPrefix(c, "I50") {
			hasI50 = true
		}
		if isCKDStageCode(c) {
			hasN18Stage = true
		}
		if strings.HasPrefix(c, "N18.6") {
			hasN186 = true
		}
	}

	// 4. Sec. I.C.9.a: Hypertension presumed causal 'with' linkage to I50 / N18
	if hasI10 && hasI50 && (hasN18Stage || hasN186) {
		issues = append(issues, domain.CodingValidationIssue{
			Code:             "HTN_COMBINATION_I13_REQUIRED",
			Severity:         domain.CodingSeverityError,
			GuidelineSection: "FY 2027 ICD-10-CM Sec. I.C.9.a.3 (p. 51)",
			Message:          "Hypertension (I10), heart failure (I50.*), and CKD (N18.*) are documented together; use combination category I13 with additional I50.* and N18.* codes instead of I10 (unless documented unrelated).",
			AffectedCodes:    []string{"I10"},
		})
		suggestions = append(suggestions, "Replace I10 with I13.0/I13.2 + specific I50.* + N18.* per Sec. I.C.9.a.3.")
	} else if hasI10 && hasI50 {
		issues = append(issues, domain.CodingValidationIssue{
			Code:             "HTN_HEART_LINKAGE_I11_REQUIRED",
			Severity:         domain.CodingSeverityError,
			GuidelineSection: "FY 2027 ICD-10-CM Sec. I.C.9.a.1 (p. 50)",
			Message:          "Hypertension (I10) and heart failure (I50.*) carry a presumed 'with' causal relationship; assign I11.0 + I50.* instead of I10 unless provider documented unrelated.",
			AffectedCodes:    []string{"I10"},
		})
		suggestions = append(suggestions, "Replace I10 with I11.0 (Hypertensive heart disease with heart failure) + specific I50.* code.")
	} else if hasI10 && (hasN18Stage || hasN186) {
		issues = append(issues, domain.CodingValidationIssue{
			Code:             "HTN_CKD_LINKAGE_I12_REQUIRED",
			Severity:         domain.CodingSeverityError,
			GuidelineSection: "FY 2027 ICD-10-CM Sec. I.C.9.a.2 (p. 50)",
			Message:          "Hypertension (I10) and CKD (N18.*) carry a presumed 'with' causal relationship; assign I12.* + N18.* instead of I10 unless provider documented unrelated.",
			AffectedCodes:    []string{"I10"},
		})
		suggestions = append(suggestions, "Replace I10 with I12.0/I12.9 + specific N18.* stage code.")
	}

	// 5. Sec. I.C.14.a.1: ESRD (N18.6) supersedes CKD stage codes (N18.1-N18.5)
	if hasN186 && hasN18Stage {
		issues = append(issues, domain.CodingValidationIssue{
			Code:             "CKD_ESRD_SUPERSEDE_ERROR",
			Severity:         domain.CodingSeverityError,
			GuidelineSection: "FY 2027 ICD-10-CM Sec. I.C.14.a.1 (p. 62)",
			Message:          "Both CKD stage (N18.1-N18.5) and ESRD (N18.6) are listed; FY 2027 guidelines state to assign N18.6 only.",
			AffectedCodes:    []string{"N18.6"},
		})
	}

	// 6. Sec. I.A.12: Excludes1 mutually exclusive Diabetes Mellitus Type 1 (E10) + Type 2 (E11)
	hasE10, hasE11, hasZ794 := false, false, false
	for _, c := range allCodes {
		switch {
		case strings.HasPrefix(c, "E10"):
			hasE10 = true
		case strings.HasPrefix(c, "E11"):
			hasE11 = true
		case strings.HasPrefix(c, "Z79.4"):
			hasZ794 = true
		}
	}
	if hasE10 && hasE11 {
		issues = append(issues, domain.CodingValidationIssue{
			Code:             "EXCLUDES1_DM_TYPE1_TYPE2_ERROR",
			Severity:         domain.CodingSeverityError,
			GuidelineSection: "FY 2027 ICD-10-CM Sec. I.A.12 (p. 9)",
			Message:          "Type 1 diabetes (E10.*) and Type 2 diabetes (E11.*) are mutually exclusive (Excludes1) and cannot be reported together.",
			AffectedCodes:    []string{"E10", "E11"},
		})
	}
	if hasE11 && !hasZ794 && strings.Contains(strings.ToLower(audit.MedicationsTreatments.HomeMedications+" "+audit.MedicationsTreatments.InpatientMedsAndIndication), "insulin") {
		issues = append(issues, domain.CodingValidationIssue{
			Code:             "DM_INSULIN_Z794_SUGGESTION",
			Severity:         domain.CodingSeverityWarning,
			GuidelineSection: "FY 2027 ICD-10-CM Sec. I.C.4.a.3 (p. 36)",
			Message:          "Type 2 diabetes (E11.*) is coded with documented insulin therapy; consider assigning Z79.4 (Long term current use of insulin) if routinely used.",
			AffectedCodes:    []string{"Z79.4"},
		})
	}

	// 7. Sec. III.C vs Sec. IV.H: Uncertain diagnoses coded only in Inpatient, never Observation/Outpatient
	statusLower := strings.ToLower(strings.TrimSpace(audit.Demographics.PatientStatus))
	isOutpatient := strings.Contains(statusLower, "observation") || strings.Contains(statusLower, "outpatient")
	dxTextLower := strings.ToLower(audit.Diagnoses.UncertainOrConflictingDiag + " " + audit.Diagnoses.PrincipalDiagnosis + " " + audit.Diagnoses.DischargeDiagnoses)
	hasUncertainTerm := strings.TrimSpace(audit.Diagnoses.UncertainOrConflictingDiag) != "" ||
		strings.Contains(dxTextLower, "probable") || strings.Contains(dxTextLower, "suspected") ||
		strings.Contains(dxTextLower, "likely") || strings.Contains(dxTextLower, "rule out")
	if isOutpatient && hasUncertainTerm {
		issues = append(issues, domain.CodingValidationIssue{
			Code:             "OUTPATIENT_UNCERTAIN_DX_ERROR",
			Severity:         domain.CodingSeverityError,
			GuidelineSection: "FY 2027 ICD-10-CM Sec. III.C & IV.H (pp. 111, 113)",
			Message:          "Uncertain diagnoses ('probable', 'suspected', 'likely', 'rule out') must NOT be coded as established in Observation or Outpatient encounters; code confirmed signs/symptoms instead.",
		})
	}

	// 8. Sec. I.B.14: Interdisciplinary clinician documentation boundaries (Malnutrition, Pressure Ulcer, BMI)
	providerDxLower := strings.ToLower(audit.Diagnoses.PrincipalDiagnosis + " " + audit.Diagnoses.SecondaryDiagnoses + " " + audit.Diagnoses.DischargeDiagnoses)
	if strings.TrimSpace(audit.Interdisciplinary.NutritionMalnutrition) != "" &&
		!strings.Contains(providerDxLower, "malnutrition") {
		issues = append(issues, domain.CodingValidationIssue{
			Code:             "SEC_IB14_CLINICIAN_EXCEPTION_BOUNDARY",
			Severity:         domain.CodingSeverityWarning,
			GuidelineSection: "FY 2027 ICD-10-CM Sec. I.B.14 (pp. 15-16)",
			Message:          "Dietitian malnutrition documentation exists without an explicit provider malnutrition diagnosis; cannot code malnutrition until queried and confirmed by provider.",
		})
	}
	if strings.Contains(strings.ToLower(audit.Interdisciplinary.WoundCarePressureUlc), "pressure") &&
		!strings.Contains(providerDxLower, "pressure") && !strings.Contains(providerDxLower, "decubitus") {
		issues = append(issues, domain.CodingValidationIssue{
			Code:             "SEC_IB14_PRESSURE_ULCER_BOUNDARY",
			Severity:         domain.CodingSeverityWarning,
			GuidelineSection: "FY 2027 ICD-10-CM Sec. I.B.14 (pp. 15-16)",
			Message:          "Wound care documents pressure injury/ulcer staging without a provider pressure ulcer diagnosis; query provider before coding.",
		})
	}
	metrics := ExtractClinicalMetrics(audit)
	if metrics.HasBMI && metrics.BMI >= 30.0 &&
		!strings.Contains(providerDxLower, "obesity") && !strings.Contains(providerDxLower, "overweight") {
		issues = append(issues, domain.CodingValidationIssue{
			Code:             "SEC_IB14_BMI_DIAGNOSIS_BOUNDARY",
			Severity:         domain.CodingSeverityWarning,
			GuidelineSection: "FY 2027 ICD-10-CM Sec. I.B.14 (pp. 15-16)",
			Message:          fmt.Sprintf("BMI %.1f is documented without an associated provider diagnosis (e.g., obesity); BMI codes require provider documentation of the clinical condition.", metrics.BMI),
		})
	}

	// 9. Sec. I.C.15 (Obstetrics), I.C.16 (Perinatal), I.C.19.e (Adverse Effects), and I.B.14 minor exceptions
	hasObCode, hasZ3A, hasDeliveryCode, hasZ37 := false, false, false, false
	hasComaOrNIHSS, hasNeuroDx := false, false
	hasY90, hasF10 := false, false
	for idx, c := range allCodes {
		if strings.HasPrefix(c, "O") && !strings.HasPrefix(c, "O09") {
			hasObCode = true
		}
		if strings.HasPrefix(c, "O80") || strings.HasPrefix(c, "O82") {
			hasDeliveryCode = true
		}
		if strings.HasPrefix(c, "Z3A") {
			hasZ3A = true
		}
		if strings.HasPrefix(c, "Z37") {
			hasZ37 = true
		}
		if strings.HasPrefix(c, "Z38") && idx > 0 {
			issues = append(issues, domain.CodingValidationIssue{
				Code:             "PERINATAL_Z38_PRINCIPAL_ERROR",
				Severity:         domain.CodingSeverityError,
				GuidelineSection: "FY 2027 ICD-10-CM Sec. I.C.16.a.2 (p. 71)",
				Message:          "Liveborn infant code (Z38.*) must be sequenced as Principal Diagnosis on the birth encounter.",
				AffectedCodes:    []string{c},
			})
		}
		// Sec. I.C.19.e.5.a: Adverse effect T36-T50 (6th char '5') cannot be principal diagnosis
		noDot := strings.ReplaceAll(c, ".", "")
		if idx == 0 && (strings.HasPrefix(c, "T3") || strings.HasPrefix(c, "T4") || strings.HasPrefix(c, "T50")) && len(noDot) >= 6 && noDot[5] == '5' {
			issues = append(issues, domain.CodingValidationIssue{
				Code:             "ADVERSE_EFFECT_SEQUENCING_ERROR",
				Severity:         domain.CodingSeverityError,
				GuidelineSection: "FY 2027 ICD-10-CM Sec. I.C.19.e.5.a (p. 80)",
				Message:          "Adverse effect drug code (T36-T50 with 6th character '5') cannot be Principal Diagnosis; sequence the manifestation/nature of the adverse effect first.",
				AffectedCodes:    []string{c},
			})
		}
		if strings.HasPrefix(c, "R40.2") || strings.HasPrefix(c, "R29.7") {
			hasComaOrNIHSS = true
		}
		if strings.HasPrefix(c, "I6") || strings.HasPrefix(c, "S06") || strings.HasPrefix(c, "G93") {
			hasNeuroDx = true
		}
		if strings.HasPrefix(c, "Y90") {
			hasY90 = true
		}
		if strings.HasPrefix(c, "F10") {
			hasF10 = true
		}
	}
	if hasObCode && !hasZ3A {
		issues = append(issues, domain.CodingValidationIssue{
			Code:             "OB_WEEKS_GESTATION_Z3A_WARNING",
			Severity:         domain.CodingSeverityWarning,
			GuidelineSection: "FY 2027 ICD-10-CM Sec. I.C.15.a (p. 63)",
			Message:          "Chapter 15 obstetric code is present without a Weeks of Gestation code (Z3A.*); verify if gestational age is documented.",
		})
	}
	if hasDeliveryCode && !hasZ37 {
		issues = append(issues, domain.CodingValidationIssue{
			Code:             "OB_OUTCOME_Z37_ERROR",
			Severity:         domain.CodingSeverityError,
			GuidelineSection: "FY 2027 ICD-10-CM Sec. I.C.15.b.5 (p. 66)",
			Message:          "Delivery code (O80/O82) requires an Outcome of Delivery code (Z37.*) on the maternal record.",
		})
	}
	if hasComaOrNIHSS && !hasNeuroDx {
		issues = append(issues, domain.CodingValidationIssue{
			Code:             "SEC_IB14_COMA_NIHSS_LINKAGE_WARNING",
			Severity:         domain.CodingSeverityWarning,
			GuidelineSection: "FY 2027 ICD-10-CM Sec. I.B.14 (pp. 15-16)",
			Message:          "Coma scale (R40.2*) or NIHSS (R29.7*) is coded without an associated TBI/stroke/encephalopathy diagnosis (I60-I69, S06, G93).",
		})
	}
	if hasY90 && !hasF10 {
		issues = append(issues, domain.CodingValidationIssue{
			Code:             "SEC_IB14_BLOOD_ALCOHOL_LINKAGE_WARNING",
			Severity:         domain.CodingSeverityWarning,
			GuidelineSection: "FY 2027 ICD-10-CM Sec. I.B.14 (pp. 15-16)",
			Message:          "Blood alcohol level code (Y90.*) requires an associated provider alcohol use/intoxication diagnosis (F10.*).",
		})
	}

	// 10. Sec. I.C.21.c.17: Chapter 21 SDOH codes (Z55-Z65) are secondary only, never Principal Diagnosis
	if len(principalCode) >= 3 && principalCode[0] == 'Z' {
		prefix := principalCode[:3]
		if prefix >= "Z55" && prefix <= "Z65" {
			issues = append(issues, domain.CodingValidationIssue{
				Code:             "SDOH_PRINCIPAL_DIAGNOSIS_ERROR",
				Severity:         domain.CodingSeverityError,
				GuidelineSection: "FY 2027 ICD-10-CM Sec. I.C.21.c.17 (p. 95)",
				Message:          "Social Determinants of Health (Z55-Z65) are secondary codes only and cannot be assigned as Principal Diagnosis.",
				AffectedCodes:    []string{principalCode},
			})
		}
	}

	hasError := false
	for _, iss := range issues {
		if iss.Severity == domain.CodingSeverityError {
			hasError = true
			break
		}
	}

	return domain.CodingValidationReport{
		AuditID:           audit.ID,
		Valid:             !hasError,
		Issues:            issues,
		SuggestedLinkages: suggestions,
		CheckedAt:         time.Now().UTC(),
	}
}

func extractCodeToken(raw string) string {
	if raw == "" {
		return ""
	}
	fields := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ' ' || r == ',' || r == ';' || r == '(' || r == ')' || r == '-'
	})
	if len(fields) == 0 {
		return ""
	}
	return fields[0]
}

func isCKDStageCode(code string) bool {
	return strings.HasPrefix(code, "N18.1") ||
		strings.HasPrefix(code, "N18.2") ||
		strings.HasPrefix(code, "N18.3") ||
		strings.HasPrefix(code, "N18.4") ||
		strings.HasPrefix(code, "N18.5")
}
