package usecase

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/otbeta/cdi-platform/internal/domain"
)

func TestBuildClinicalIndicatorsAndMarkdownTemplate(t *testing.T) {
	audit := &domain.CDIAudit{
		ID: "aud_1",
		Demographics: domain.PatientDemographics{
			EncounterID: "ENC-2026-999",
			PatientMRN:  "MRN-111",
		},
		HistoryAndPhysical: domain.HistoryAndPhysicalSection{
			HistoryAndPhysical:  "Admitted with dyspnea and fever.",
			PhysicalExamination: "BP 92/58, HR 118, bibasilar crackles.",
		},
		PhysicianDocs: domain.PhysicianDocumentationSection{
			DailyProgressNotes: "Continues on IV furosemide and ceftriaxone.",
		},
		LaboratoryResults: domain.LaboratoryResultsSection{
			CMPOrBMP: "Cr 2.4 mg/dL (baseline 1.2)",
			Lactate:  "3.1 mmol/L",
		},
		RadiologyImaging: domain.RadiologyAndImagingSection{
			XRay: "CXR bilateral pulmonary edema.",
		},
		MedicationsTreatments: domain.MedicationsAndTreatmentsSection{
			Antibiotics: "IV Ceftriaxone 2g daily",
		},
		EmergencyDepartment: domain.EmergencyDepartmentSection{
			ChiefComplaint: "Shortness of breath",
		},
	}

	ci := buildClinicalIndicatorsSummary(audit)
	if !strings.Contains(ci.HistoryAndPhysical, "dyspnea") {
		t.Fatalf("expected H&P summary, got %q", ci.HistoryAndPhysical)
	}
	if !strings.Contains(ci.VitalSigns, "BP 92/58") {
		t.Fatalf("expected VitalSigns extraction, got %q", ci.VitalSigns)
	}

	report := &domain.CDIAuditReport{
		ReportID:                    "rpt_1",
		AuditID:                     "aud_1",
		EncounterID:                 "ENC-2026-999",
		PatientMRN:                  "MRN-111",
		GuidelineCycle:              "FY 2027 ICD-10-CM",
		GeneratedAt:                 time.Now().UTC(),
		ClinicalIndicators:          ci,
		DocumentationClarifications: []string{"Acute Kidney Injury: Cr 2.4 vs baseline 1.2 without documented AKI."},
		PhysicianQueryStatements:    []string{"Based on your clinical judgment and the clinical findings documented above, please clarify whether Acute Kidney Injury is present for this encounter."},
	}

	md := renderMarkdownAuditReport(audit, report)
	for _, required := range []string{
		"## Clinical Indicators",
		"The following clinical findings are documented in the patient's medical record:",
		"**History and Physical:**",
		"**Physician Progress Notes:**",
		"**Laboratory Findings:**",
		"**Vital Signs:**",
		"**Diagnostic Studies:**",
		"**Physical Examination:**",
		"**Treatment and Interventions:**",
		"**Additional Clinical Findings:**",
		"## Documentation Clarification",
		"## Physician Query",
	} {
		if !strings.Contains(md, required) {
			t.Fatalf("markdown report missing %q", required)
		}
	}

	pdfBytes, err := RenderAuditReportPDF(report)
	if err != nil {
		t.Fatalf("RenderAuditReportPDF failed: %v", err)
	}
	if !bytes.HasPrefix(pdfBytes, []byte("%PDF-")) {
		t.Fatalf("expected PDF header")
	}

	docxBytes, err := RenderAuditReportDOCX(report)
	if err != nil {
		t.Fatalf("RenderAuditReportDOCX failed: %v", err)
	}
	if !bytes.HasPrefix(docxBytes, []byte("PK")) {
		t.Fatalf("expected ZIP/DOCX header")
	}

	if isKeywordAffirmedInText("Sepsis negative on repeat blood cultures.", "sepsis") {
		t.Fatalf("expected negated keyword to not be affirmed")
	}
	bio := biomarkerEvidenceForRule("RENAL_AKI_001", domain.ClinicalMetrics{
		IsAKIByKDIGO:       true,
		CreatinineCurrent:  2.40,
		CreatinineBaseline: 1.20,
		CreatinineDelta:    1.20,
	})
	if !strings.Contains(bio, "Creatinine 2.40") {
		t.Fatalf("expected quantitative biomarker evidence, got %q", bio)
	}
}
