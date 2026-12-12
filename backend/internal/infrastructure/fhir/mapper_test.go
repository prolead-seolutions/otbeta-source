package fhir

import "testing"

func TestParseFHIRBundleToAudit(t *testing.T) {
	raw := []byte(`{
		"resourceType": "Bundle",
		"entry": [
			{"resource": {"resourceType": "Patient", "id": "pat-1", "gender": "female", "birthDate": "1952-03-14", "identifier": [{"value": "MRN-99102"}]}},
			{"resource": {"resourceType": "Encounter", "id": "ENC-FHIR-1", "class": {"code": "IMP", "display": "inpatient"}, "period": {"start": "2026-11-20T08:00:00Z"}, "reasonCode": [{"text": "Shortness of breath"}]}},
			{"resource": {"resourceType": "Condition", "code": {"coding": [{"code": "I50.9", "display": "Heart failure, unspecified"}]}}},
			{"resource": {"resourceType": "Observation", "code": {"text": "Creatinine"}, "valueQuantity": {"value": 2.3, "unit": "mg/dL"}}},
			{"resource": {"resourceType": "Observation", "code": {"text": "Lactate"}, "valueQuantity": {"value": 3.4, "unit": "mmol/L"}}},
			{"resource": {"resourceType": "MedicationRequest", "medicationCodeableConcept": {"text": "Furosemide 40 mg IV"}}}
		]
	}`)

	audit, err := ParseFHIRBundleToAudit(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if audit.Demographics.PatientMRN != "MRN-99102" || audit.Demographics.EncounterID != "ENC-FHIR-1" {
		t.Fatalf("unexpected demographics: %+v", audit.Demographics)
	}
	if audit.LaboratoryResults.CMPOrBMP == "" || audit.LaboratoryResults.Lactate == "" {
		t.Fatalf("expected labs to be populated, got %+v", audit.LaboratoryResults)
	}
	if audit.MedicationsTreatments.InpatientMedsAndIndication == "" {
		t.Fatalf("expected medications to be populated")
	}
}
