package domain

import (
	"strings"
	"time"
)

// AuditStatus tracks where a chart audit sits in the CDI workflow.
type AuditStatus string

const (
	AuditStatusDraft          AuditStatus = "draft"
	AuditStatusInReview       AuditStatus = "in_review"
	AuditStatusQueryPending   AuditStatus = "query_pending"
	AuditStatusCompleted      AuditStatus = "completed"
)

// POAIndicator represents Appendix I Present on Admission reporting values.
type POAIndicator string

const (
	POAYes           POAIndicator = "Y" // Present at time of inpatient admission
	POANo            POAIndicator = "N" // Not present at time of inpatient admission
	POAUnknown       POAIndicator = "U" // Documentation insufficient to determine
	POAClinUndet     POAIndicator = "W" // Clinically undetermined
	POAExempt        POAIndicator = "E" // Exempt from POA reporting (or 1)
)

// PatientDemographics models Section 1: Patient Demographics and Encounter.
type PatientDemographics struct {
	PatientMRN    string `json:"patientMrn"`
	EncounterID   string `json:"encounterId"`
	DateOfBirth   string `json:"dateOfBirth"`
	Gender        string `json:"gender"`
	AdmissionDate string `json:"admissionDate"`
	AdmissionTime string `json:"admissionTime"`
	DischargeDate string `json:"dischargeDate"`
	DischargeTime string `json:"dischargeTime"`
	PatientStatus string `json:"patientStatus"` // inpatient, observation, outpatient_surgery
}

// AuditInformation models Section 2: Audit Information.
type AuditInformation struct {
	ReviewDate   string      `json:"reviewDate"`
	Auditor      string      `json:"auditor"`
	Status       AuditStatus `json:"status"`
	AuditorNotes string      `json:"auditorNotes,omitempty"`
}

// EmergencyDepartmentSection models Section 3: Emergency Department.
type EmergencyDepartmentSection struct {
	ChiefComplaint string `json:"chiefComplaint"`
	EDNotes        string `json:"edNotes"`
	EDDiagnoses    string `json:"edDiagnoses"`
}

// HistoryAndPhysicalSection models Section 4: History and Physical.
type HistoryAndPhysicalSection struct {
	HistoryAndPhysical       string `json:"historyAndPhysical"`
	HistoryOfPresentIllness  string `json:"historyOfPresentIllness"`
	PastMedicalSurgicalHist  string `json:"pastMedicalSurgicalHistory"`
	FamilyAndSocialHistory   string `json:"familyAndSocialHistory"`
	PhysicalExamination      string `json:"physicalExamination"`
	AssessmentAndPlan        string `json:"assessmentAndPlan"`
}

// DiagnosisEntry captures structured ICD-10-CM codes with POA indicators.
type DiagnosisEntry struct {
	Code        string       `json:"code"`
	Description string       `json:"description"`
	POA         POAIndicator `json:"poa"`
	Role        string       `json:"role"` // principal, secondary, admitting, discharge
}

// DiagnosesSection models Section 5: Diagnoses.
type DiagnosesSection struct {
	AdmittingDiagnosis           string `json:"admittingDiagnosis"`
	PrincipalDiagnosis           string `json:"principalDiagnosis"`
	SecondaryDiagnoses           string `json:"secondaryDiagnoses"`
	DifferentialDiagnoses        string `json:"differentialDiagnoses"`
	DischargeDiagnoses           string `json:"dischargeDiagnoses"`
	UncertainOrConflictingDiag   string `json:"uncertainOrConflictingDiagnoses"`
}

// LaboratoryResultsSection models Section 6: Laboratory Results.
type LaboratoryResultsSection struct {
	CBC                      string `json:"cbc"`
	CMPOrBMP                 string `json:"cmpOrBmp"`
	ABGOrVBG                 string `json:"abgOrVbg"`
	Lactate                  string `json:"lactate"`
	TroponinOrBNP            string `json:"troponinOrBnp"`
	CulturesAndMicrobiology  string `json:"culturesAndMicrobiology"`
	Coagulation              string `json:"coagulation"`
	OtherLabsAndTrends       string `json:"otherLabsAndTrends"`
}

// PhysicianDocumentationSection models Section 7: Physician Documentation.
type PhysicianDocumentationSection struct {
	DailyProgressNotes       string `json:"dailyProgressNotes"`
	ConsultationsSpecialists string `json:"consultationsAndSpecialistNotes"`
	DischargeSummary         string `json:"dischargeSummary"`
	ConflictingDocumentation string `json:"conflictingDocumentation"`
}

// MedicationsAndTreatmentsSection models Section 8: Medications and Treatments.
type MedicationsAndTreatmentsSection struct {
	HomeMedications            string `json:"homeMedications"`
	InpatientMedsAndIndication string `json:"inpatientMedicationsAndIndications"`
	Antibiotics                string `json:"antibiotics"`
	IVFluidsAndVasopressors    string `json:"ivFluidsAndVasopressors"`
	OtherTreatmentsAndResponse string `json:"otherTreatmentsAndResponse"`
	IVFluids                   string `json:"ivFluids"`
	OtherMedications           string `json:"otherMedications"`
}

// SurgeryAndProceduresSection models Section 9: Surgery and Procedures.
type SurgeryAndProceduresSection struct {
	OperativeReport string `json:"operativeReport"`
	ProcedureNotes  string `json:"procedureNotes"`
	Complications   string `json:"complications"`
	ImplantsDevices string `json:"implantsAndDevices"`
}

// RadiologyAndImagingSection models Section 10: Radiology and Imaging.
type RadiologyAndImagingSection struct {
	XRay         string `json:"xray"`
	CTScan       string `json:"ctScan"`
	MRI          string `json:"mri"`
	Ultrasound   string `json:"ultrasound"`
	PETNuclear   string `json:"petNuclearMedicine"`
	OtherImaging string `json:"otherImaging"`
}

// CardiacRespiratoryDiagnosticsSection models Section 11: Cardiac & Respiratory Diagnostics.
type CardiacRespiratoryDiagnosticsSection struct {
	EKG                     string `json:"ekg"`
	EchocardiogramEF        string `json:"echocardiogramEf"`
	StressTest              string `json:"stressTest"`
	CardiacCatheterization  string `json:"cardiacCatheterization"`
	OxygenRequirements      string `json:"oxygenRequirementsAndBaseline"`
	MechanicalVentilation   string `json:"mechanicalVentilationBipapCpap"`
}

// InterdisciplinarySection models Section 12: Interdisciplinary Documentation (FY2027 Sec. I.B.14).
type InterdisciplinarySection struct {
	NutritionMalnutrition string `json:"nutritionMalnutritionAssessment"`
	WoundCarePressureUlc  string `json:"woundCarePressureInjuryStaging"`
	PTOTSpeechTherapy     string `json:"ptOtSpeechTherapy"`
}

// ClinicalValidationSection models Section 13: Clinical Validation.
type ClinicalValidationSection struct {
	ContradictoryFindings string `json:"contradictoryFindings"`
	Treatment             string `json:"treatment"`
}

// CodingAndDRGAuditSection models Section 14: Coding and DRG Review and Final Audit.
type CodingAndDRGAuditSection struct {
	ProposedPrincipalICD10CM string           `json:"proposedPrincipalIcd10Cm"`
	WorkingMSDRG             string           `json:"workingMsDrg"`
	FinalMSDRG               string           `json:"finalMsDrg"`
	SOIROM                   string           `json:"soiRom"`
	SecondaryICD10AndPOA     []DiagnosisEntry `json:"secondaryIcd10CodesAndPoa"`
	ICD10PCSProcedures       string           `json:"icd10PcsProcedures"`
	CCMCCReview              string           `json:"ccMccReview"`
	SequencingAndRationale   string           `json:"sequencingAndCodingRationale"`
	DocumentationDeficiencies string          `json:"documentationDeficiencies"`
	Recommendations          string           `json:"recommendations"`
}

// CDIAudit is the root aggregate representing a complete encounter CDI Documentation Audit.
type CDIAudit struct {
	ID                    string                               `json:"id"`
	OwnerUserID           string                               `json:"ownerUserId,omitempty"`
	Demographics          PatientDemographics                  `json:"demographics"`
	AuditInfo            AuditInformation                     `json:"auditInfo"`
	EmergencyDepartment  EmergencyDepartmentSection           `json:"emergencyDepartment"`
	HistoryAndPhysical   HistoryAndPhysicalSection            `json:"historyAndPhysical"`
	Diagnoses            DiagnosesSection                     `json:"diagnoses"`
	LaboratoryResults    LaboratoryResultsSection             `json:"laboratoryResults"`
	PhysicianDocs        PhysicianDocumentationSection        `json:"physicianDocumentation"`
	MedicationsTreatments MedicationsAndTreatmentsSection     `json:"medicationsAndTreatments"`
	SurgeryProcedures    SurgeryAndProceduresSection          `json:"surgeryAndProcedures"`
	RadiologyImaging     RadiologyAndImagingSection           `json:"radiologyAndImaging"`
	CardiacRespiratory   CardiacRespiratoryDiagnosticsSection `json:"cardiacAndRespiratoryDiagnostics"`
	Interdisciplinary    InterdisciplinarySection             `json:"interdisciplinaryDocumentation"`
	ClinicalValidation   ClinicalValidationSection            `json:"clinicalValidation"`
	CodingAudit          CodingAndDRGAuditSection             `json:"codingAndDrgAudit"`
	CreatedAt            time.Time                            `json:"createdAt"`
	UpdatedAt            time.Time                            `json:"updatedAt"`
}

// ClinicalSourceSnippet pairs a source section name with its documented text for evidence provenance.
type ClinicalSourceSnippet struct {
	Source string `json:"source"`
	Text   string `json:"text"`
}

// ProviderDiagnosisSources returns sections authored by legally accountable providers (FY2027 Intro & I.A.19).
func (a *CDIAudit) ProviderDiagnosisSources() []ClinicalSourceSnippet {
	return nonEmptySnippets([]ClinicalSourceSnippet{
		{Source: "ED Diagnoses", Text: a.EmergencyDepartment.EDDiagnoses},
		{Source: "ED Notes", Text: a.EmergencyDepartment.EDNotes},
		{Source: "H&P Assessment & Plan", Text: a.HistoryAndPhysical.AssessmentAndPlan},
		{Source: "Admitting Diagnosis", Text: a.Diagnoses.AdmittingDiagnosis},
		{Source: "Principal Diagnosis", Text: a.Diagnoses.PrincipalDiagnosis},
		{Source: "Secondary Diagnoses", Text: a.Diagnoses.SecondaryDiagnoses},
		{Source: "Differential Diagnoses", Text: a.Diagnoses.DifferentialDiagnoses},
		{Source: "Discharge Diagnoses", Text: a.Diagnoses.DischargeDiagnoses},
		{Source: "Uncertain/Conflicting Diagnoses", Text: a.Diagnoses.UncertainOrConflictingDiag},
		{Source: "Daily Progress Notes", Text: a.PhysicianDocs.DailyProgressNotes},
		{Source: "Consultations & Specialist Notes", Text: a.PhysicianDocs.ConsultationsSpecialists},
		{Source: "Discharge Summary", Text: a.PhysicianDocs.DischargeSummary},
		{Source: "Operative Report", Text: a.SurgeryProcedures.OperativeReport},
	})
}

// ClinicalEvidenceSources returns objective diagnostic, lab, medication, and interdisciplinary sources.
func (a *CDIAudit) ClinicalEvidenceSources() []ClinicalSourceSnippet {
	return nonEmptySnippets([]ClinicalSourceSnippet{
		{Source: "Chief Complaint", Text: a.EmergencyDepartment.ChiefComplaint},
		{Source: "HPI", Text: a.HistoryAndPhysical.HistoryOfPresentIllness},
		{Source: "Past Medical/Surgical History", Text: a.HistoryAndPhysical.PastMedicalSurgicalHist},
		{Source: "Physical Exam", Text: a.HistoryAndPhysical.PhysicalExamination},
		{Source: "Labs: CBC", Text: a.LaboratoryResults.CBC},
		{Source: "Labs: CMP/BMP", Text: a.LaboratoryResults.CMPOrBMP},
		{Source: "Labs: ABG/VBG", Text: a.LaboratoryResults.ABGOrVBG},
		{Source: "Labs: Lactate", Text: a.LaboratoryResults.Lactate},
		{Source: "Labs: Troponin/BNP", Text: a.LaboratoryResults.TroponinOrBNP},
		{Source: "Labs: Cultures & Microbiology", Text: a.LaboratoryResults.CulturesAndMicrobiology},
		{Source: "Labs: Coagulation", Text: a.LaboratoryResults.Coagulation},
		{Source: "Labs: Other & Trends", Text: a.LaboratoryResults.OtherLabsAndTrends},
		{Source: "Meds: Home", Text: a.MedicationsTreatments.HomeMedications},
		{Source: "Meds: Inpatient & Indications", Text: a.MedicationsTreatments.InpatientMedsAndIndication},
		{Source: "Meds: Antibiotics", Text: a.MedicationsTreatments.Antibiotics},
		{Source: "Meds: IV Fluids & Vasopressors", Text: a.MedicationsTreatments.IVFluidsAndVasopressors},
		{Source: "Meds: Other Treatments", Text: a.MedicationsTreatments.OtherTreatmentsAndResponse},
		{Source: "Radiology: X-ray", Text: a.RadiologyImaging.XRay},
		{Source: "Radiology: CT", Text: a.RadiologyImaging.CTScan},
		{Source: "Radiology: MRI", Text: a.RadiologyImaging.MRI},
		{Source: "Radiology: Ultrasound", Text: a.RadiologyImaging.Ultrasound},
		{Source: "Cardiac: EKG", Text: a.CardiacRespiratory.EKG},
		{Source: "Cardiac: Echocardiogram / EF", Text: a.CardiacRespiratory.EchocardiogramEF},
		{Source: "Respiratory: O2 Requirements", Text: a.CardiacRespiratory.OxygenRequirements},
		{Source: "Respiratory: Mech Vent / BiPAP / CPAP", Text: a.CardiacRespiratory.MechanicalVentilation},
		{Source: "Interdisciplinary: Nutrition/Malnutrition", Text: a.Interdisciplinary.NutritionMalnutrition},
		{Source: "Interdisciplinary: Wound/Pressure Injury", Text: a.Interdisciplinary.WoundCarePressureUlc},
		{Source: "Interdisciplinary: PT/OT/SLP", Text: a.Interdisciplinary.PTOTSpeechTherapy},
		{Source: "Surgery: Complications", Text: a.SurgeryProcedures.Complications},
	})
}

func nonEmptySnippets(in []ClinicalSourceSnippet) []ClinicalSourceSnippet {
	out := make([]ClinicalSourceSnippet, 0, len(in))
	for _, s := range in {
		if strings.TrimSpace(s.Text) != "" {
			out = append(out, s)
		}
	}
	return out
}
