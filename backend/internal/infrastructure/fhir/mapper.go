package fhir

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/otbeta/cdi-platform/internal/domain"
)

type fhirBundle struct {
	ResourceType string            `json:"resourceType"`
	Entry        []fhirBundleEntry `json:"entry"`
}

type fhirBundleEntry struct {
	Resource json.RawMessage `json:"resource"`
}

type fhirBase struct {
	ResourceType string `json:"resourceType"`
	ID           string `json:"id"`
}

type fhirCodeableConcept struct {
	Text   string       `json:"text"`
	Coding []fhirCoding `json:"coding"`
}

type fhirCoding struct {
	System  string `json:"system"`
	Code    string `json:"code"`
	Display string `json:"display"`
}

type fhirPatient struct {
	ID         string `json:"id"`
	Gender     string `json:"gender"`
	BirthDate  string `json:"birthDate"`
	Identifier []struct {
		Value string `json:"value"`
	} `json:"identifier"`
}

type fhirEncounter struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Class  struct {
		Code    string `json:"code"`
		Display string `json:"display"`
	} `json:"class"`
	Period struct {
		Start string `json:"start"`
		End   string `json:"end"`
	} `json:"period"`
	ReasonCode []fhirCodeableConcept `json:"reasonCode"`
}

type fhirCondition struct {
	Code       fhirCodeableConcept   `json:"code"`
	Category   []fhirCodeableConcept `json:"category"`
	ClinicalSt fhirCodeableConcept   `json:"clinicalStatus"`
}

type fhirObservation struct {
	Code          fhirCodeableConcept `json:"code"`
	ValueQuantity *struct {
		Value float64 `json:"value"`
		Unit  string  `json:"unit"`
	} `json:"valueQuantity"`
	ValueString string `json:"valueString"`
}

type fhirMedicationRequest struct {
	MedicationCodeableConcept fhirCodeableConcept `json:"medicationCodeableConcept"`
}

type fhirDiagnosticReport struct {
	Code       fhirCodeableConcept `json:"code"`
	Conclusion string              `json:"conclusion"`
}

// ParseFHIRBundleToAudit converts an HL7 FHIR R4 Bundle into a 14-section domain.CDIAudit.
func ParseFHIRBundleToAudit(raw []byte) (*domain.CDIAudit, error) {
	var bundle fhirBundle
	if err := json.Unmarshal(raw, &bundle); err != nil {
		return nil, &domain.DomainError{Sentinel: domain.ErrInvalidInput, Message: "invalid FHIR R4 JSON bundle"}
	}
	if !strings.EqualFold(bundle.ResourceType, "Bundle") {
		return nil, &domain.DomainError{Sentinel: domain.ErrInvalidInput, Message: "expected FHIR resourceType 'Bundle'"}
	}

	audit := &domain.CDIAudit{
		AuditInfo: domain.AuditInformation{
			ReviewDate: time.Now().UTC().Format("2006-01-02"),
			Auditor:    "FHIR R4 Importer",
			Status:     domain.AuditStatusDraft,
		},
		Demographics: domain.PatientDemographics{
			PatientStatus: "Inpatient",
		},
	}

	var conditions, labs, meds, imaging []string

	for _, entry := range bundle.Entry {
		var base fhirBase
		if err := json.Unmarshal(entry.Resource, &base); err != nil {
			continue
		}

		switch base.ResourceType {
		case "Patient":
			var p fhirPatient
			if err := json.Unmarshal(entry.Resource, &p); err == nil {
				audit.Demographics.Gender = p.Gender
				audit.Demographics.DateOfBirth = p.BirthDate
				if len(p.Identifier) > 0 && p.Identifier[0].Value != "" {
					audit.Demographics.PatientMRN = p.Identifier[0].Value
				} else {
					audit.Demographics.PatientMRN = p.ID
				}
			}

		case "Encounter":
			var e fhirEncounter
			if err := json.Unmarshal(entry.Resource, &e); err == nil {
				audit.Demographics.EncounterID = e.ID
				if len(e.Period.Start) >= 10 {
					audit.Demographics.AdmissionDate = e.Period.Start[:10]
				}
				if len(e.Period.End) >= 10 {
					audit.Demographics.DischargeDate = e.Period.End[:10]
				}
				cls := strings.ToLower(e.Class.Code + " " + e.Class.Display)
				if strings.Contains(cls, "obs") {
					audit.Demographics.PatientStatus = "Observation"
				} else if strings.Contains(cls, "amb") || strings.Contains(cls, "outpatient") {
					audit.Demographics.PatientStatus = "Outpatient Surgery"
				}
				for _, r := range e.ReasonCode {
					if txt := conceptText(r); txt != "" {
						audit.EmergencyDepartment.ChiefComplaint = appendLine(audit.EmergencyDepartment.ChiefComplaint, txt)
					}
				}
			}

		case "Condition":
			var c fhirCondition
			if err := json.Unmarshal(entry.Resource, &c); err == nil {
				if txt := conceptText(c.Code); txt != "" {
					conditions = append(conditions, txt)
				}
			}

		case "Observation":
			var o fhirObservation
			if err := json.Unmarshal(entry.Resource, &o); err == nil {
				name := conceptText(o.Code)
				val := strings.TrimSpace(o.ValueString)
				if o.ValueQuantity != nil {
					val = strings.TrimSpace(fmt.Sprintf("%.2f %s", o.ValueQuantity.Value, o.ValueQuantity.Unit))
				}
				if name != "" && val != "" {
					line := fmt.Sprintf("%s: %s", name, val)
					lower := strings.ToLower(name)
					switch {
					case strings.Contains(lower, "lactate"):
						audit.LaboratoryResults.Lactate = appendLine(audit.LaboratoryResults.Lactate, line)
					case strings.Contains(lower, "bnp") || strings.Contains(lower, "troponin"):
						audit.LaboratoryResults.TroponinOrBNP = appendLine(audit.LaboratoryResults.TroponinOrBNP, line)
					case strings.Contains(lower, "creatinine") || strings.Contains(lower, "bun") || strings.Contains(lower, "egfr"):
						audit.LaboratoryResults.CMPOrBMP = appendLine(audit.LaboratoryResults.CMPOrBMP, line)
					case strings.Contains(lower, "ejection fraction") || strings.Contains(lower, "lvef"):
						audit.CardiacRespiratory.EchocardiogramEF = appendLine(audit.CardiacRespiratory.EchocardiogramEF, line)
					default:
						labs = append(labs, line)
					}
				}
			}

		case "MedicationRequest":
			var m fhirMedicationRequest
			if err := json.Unmarshal(entry.Resource, &m); err == nil {
				if txt := conceptText(m.MedicationCodeableConcept); txt != "" {
					meds = append(meds, txt)
				}
			}

		case "DiagnosticReport":
			var d fhirDiagnosticReport
			if err := json.Unmarshal(entry.Resource, &d); err == nil {
				title := conceptText(d.Code)
				if d.Conclusion != "" {
					imaging = append(imaging, fmt.Sprintf("%s: %s", title, d.Conclusion))
				}
			}
		}
	}

	if len(conditions) > 0 {
		audit.Diagnoses.SecondaryDiagnoses = strings.Join(conditions, "; ")
	}
	if len(labs) > 0 {
		audit.LaboratoryResults.OtherLabsAndTrends = strings.Join(labs, "; ")
	}
	if len(meds) > 0 {
		audit.MedicationsTreatments.InpatientMedsAndIndication = strings.Join(meds, "; ")
	}
	if len(imaging) > 0 {
		audit.RadiologyImaging.OtherImaging = strings.Join(imaging, "\n")
	}

	return audit, nil
}

func conceptText(c fhirCodeableConcept) string {
	if strings.TrimSpace(c.Text) != "" {
		return strings.TrimSpace(c.Text)
	}
	for _, coding := range c.Coding {
		if strings.TrimSpace(coding.Display) != "" {
			if strings.TrimSpace(coding.Code) != "" {
				return fmt.Sprintf("%s (%s)", coding.Display, coding.Code)
			}
			return coding.Display
		}
		if strings.TrimSpace(coding.Code) != "" {
			return coding.Code
		}
	}
	return ""
}

func appendLine(existing, line string) string {
	if strings.TrimSpace(existing) == "" {
		return line
	}
	return existing + "; " + line
}
