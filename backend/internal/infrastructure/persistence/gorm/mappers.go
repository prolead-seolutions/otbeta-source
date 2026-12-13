package gormpersistence

import (
	"encoding/json"

	"github.com/otbeta/cdi-platform/internal/domain"
)

func marshalJSON(v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func unmarshalJSON[T any](raw string) (T, error) {
	var out T
	if raw == "" {
		return out, nil
	}
	err := json.Unmarshal([]byte(raw), &out)
	return out, err
}

func auditToModel(a *domain.CDIAudit) (*AuditModel, error) {
	demographics, err := marshalJSON(a.Demographics)
	if err != nil {
		return nil, err
	}
	auditInfo, err := marshalJSON(a.AuditInfo)
	if err != nil {
		return nil, err
	}
	ed, err := marshalJSON(a.EmergencyDepartment)
	if err != nil {
		return nil, err
	}
	hp, err := marshalJSON(a.HistoryAndPhysical)
	if err != nil {
		return nil, err
	}
	dx, err := marshalJSON(a.Diagnoses)
	if err != nil {
		return nil, err
	}
	labs, err := marshalJSON(a.LaboratoryResults)
	if err != nil {
		return nil, err
	}
	pdocs, err := marshalJSON(a.PhysicianDocs)
	if err != nil {
		return nil, err
	}
	meds, err := marshalJSON(a.MedicationsTreatments)
	if err != nil {
		return nil, err
	}
	surg, err := marshalJSON(a.SurgeryProcedures)
	if err != nil {
		return nil, err
	}
	rad, err := marshalJSON(a.RadiologyImaging)
	if err != nil {
		return nil, err
	}
	cardResp, err := marshalJSON(a.CardiacRespiratory)
	if err != nil {
		return nil, err
	}
	inter, err := marshalJSON(a.Interdisciplinary)
	if err != nil {
		return nil, err
	}
	clinVal, err := marshalJSON(a.ClinicalValidation)
	if err != nil {
		return nil, err
	}
	coding, err := marshalJSON(a.CodingAudit)
	if err != nil {
		return nil, err
	}

	return &AuditModel{
		ID:                     a.ID,
		OwnerUserID:            a.OwnerUserID,
		PatientMRN:             a.Demographics.PatientMRN,
		EncounterID:            a.Demographics.EncounterID,
		Status:                 string(a.AuditInfo.Status),
		DemographicsJSON:       demographics,
		AuditInfoJSON:          auditInfo,
		EmergencyDeptJSON:      ed,
		HistoryPhysicalJSON:    hp,
		DiagnosesJSON:          dx,
		LaboratoryJSON:         labs,
		PhysicianDocsJSON:      pdocs,
		MedicationsJSON:        meds,
		SurgeryProceduresJSON:  surg,
		RadiologyJSON:          rad,
		CardiacRespJSON:        cardResp,
		InterdisciplinaryJSON:  inter,
		ClinicalValidationJSON: clinVal,
		CodingAuditJSON:        coding,
		CreatedAt:              a.CreatedAt,
		UpdatedAt:              a.UpdatedAt,
	}, nil
}

func auditToDomain(m *AuditModel) (*domain.CDIAudit, error) {
	demographics, err := unmarshalJSON[domain.PatientDemographics](m.DemographicsJSON)
	if err != nil {
		return nil, err
	}
	auditInfo, err := unmarshalJSON[domain.AuditInformation](m.AuditInfoJSON)
	if err != nil {
		return nil, err
	}
	ed, err := unmarshalJSON[domain.EmergencyDepartmentSection](m.EmergencyDeptJSON)
	if err != nil {
		return nil, err
	}
	hp, err := unmarshalJSON[domain.HistoryAndPhysicalSection](m.HistoryPhysicalJSON)
	if err != nil {
		return nil, err
	}
	dx, err := unmarshalJSON[domain.DiagnosesSection](m.DiagnosesJSON)
	if err != nil {
		return nil, err
	}
	labs, err := unmarshalJSON[domain.LaboratoryResultsSection](m.LaboratoryJSON)
	if err != nil {
		return nil, err
	}
	pdocs, err := unmarshalJSON[domain.PhysicianDocumentationSection](m.PhysicianDocsJSON)
	if err != nil {
		return nil, err
	}
	meds, err := unmarshalJSON[domain.MedicationsAndTreatmentsSection](m.MedicationsJSON)
	if err != nil {
		return nil, err
	}
	surg, err := unmarshalJSON[domain.SurgeryAndProceduresSection](m.SurgeryProceduresJSON)
	if err != nil {
		return nil, err
	}
	rad, err := unmarshalJSON[domain.RadiologyAndImagingSection](m.RadiologyJSON)
	if err != nil {
		return nil, err
	}
	cardResp, err := unmarshalJSON[domain.CardiacRespiratoryDiagnosticsSection](m.CardiacRespJSON)
	if err != nil {
		return nil, err
	}
	inter, err := unmarshalJSON[domain.InterdisciplinarySection](m.InterdisciplinaryJSON)
	if err != nil {
		return nil, err
	}
	clinVal, err := unmarshalJSON[domain.ClinicalValidationSection](m.ClinicalValidationJSON)
	if err != nil {
		return nil, err
	}
	coding, err := unmarshalJSON[domain.CodingAndDRGAuditSection](m.CodingAuditJSON)
	if err != nil {
		return nil, err
	}

	return &domain.CDIAudit{
		ID:                    m.ID,
		OwnerUserID:           m.OwnerUserID,
		Demographics:          demographics,
		AuditInfo:             auditInfo,
		EmergencyDepartment:   ed,
		HistoryAndPhysical:    hp,
		Diagnoses:             dx,
		LaboratoryResults:     labs,
		PhysicianDocs:         pdocs,
		MedicationsTreatments: meds,
		SurgeryProcedures:     surg,
		RadiologyImaging:      rad,
		CardiacRespiratory:    cardResp,
		Interdisciplinary:     inter,
		ClinicalValidation:    clinVal,
		CodingAudit:           coding,
		CreatedAt:             m.CreatedAt,
		UpdatedAt:             m.UpdatedAt,
	}, nil
}

func ruleToModel(r *domain.CDIRule) (*RuleModel, error) {
	trig, err := marshalJSON(r.TriggerKeywords)
	if err != nil {
		return nil, err
	}
	req, err := marshalJSON(r.RequiredIndicators)
	if err != nil {
		return nil, err
	}
	sup, err := marshalJSON(r.SupportingIndicators)
	if err != nil {
		return nil, err
	}
	contra, err := marshalJSON(r.ContradictoryIndicators)
	if err != nil {
		return nil, err
	}
	docReq, err := marshalJSON(r.DocumentationRequired)
	if err != nil {
		return nil, err
	}
	excl, err := marshalJSON(r.ExclusionCriteria)
	if err != nil {
		return nil, err
	}
	allowed, err := marshalJSON(r.AllowedResponses)
	if err != nil {
		return nil, err
	}
	prohibited, err := marshalJSON(r.ProhibitedResponses)
	if err != nil {
		return nil, err
	}

	return &RuleModel{
		ID:                       r.ID,
		RuleID:                   r.RuleID,
		RuleName:                 r.RuleName,
		RuleLayer:                string(r.RuleLayer),
		ClinicalCategory:         r.ClinicalCategory,
		ClinicalFamily:           r.ClinicalFamily,
		TriggerInEvidenceOnly:    r.TriggerInEvidenceOnly,
		TriggerKeywordsJSON:      trig,
		RequiredIndicatorsJSON:   req,
		SupportingIndicatorsJSON: sup,
		ContradictoryJSON:        contra,
		DocRequiredJSON:          docReq,
		ExclusionCriteriaJSON:    excl,
		QueryThreshold:           r.QueryThreshold,
		GapType:                  string(r.GapType),
		QueryType:                string(r.QueryType),
		AllowedResponsesJSON:     allowed,
		ProhibitedResponsesJSON:  prohibited,
		QueryTemplate:            r.QueryTemplate,
		HumanReviewRequired:      r.HumanReviewRequired,
		Priority:                 string(r.Priority),
		RuleVersion:              r.RuleVersion,
		GuidelineSource:          r.GuidelineSource,
		EffectiveDate:            r.EffectiveDate,
		Active:                   r.Active,
	}, nil
}

func ruleToDomain(m *RuleModel) (*domain.CDIRule, error) {
	trig, err := unmarshalJSON[[]string](m.TriggerKeywordsJSON)
	if err != nil {
		return nil, err
	}
	req, err := unmarshalJSON[[]string](m.RequiredIndicatorsJSON)
	if err != nil {
		return nil, err
	}
	sup, err := unmarshalJSON[[]string](m.SupportingIndicatorsJSON)
	if err != nil {
		return nil, err
	}
	contra, err := unmarshalJSON[[]string](m.ContradictoryJSON)
	if err != nil {
		return nil, err
	}
	docReq, err := unmarshalJSON[[]string](m.DocRequiredJSON)
	if err != nil {
		return nil, err
	}
	excl, err := unmarshalJSON[[]string](m.ExclusionCriteriaJSON)
	if err != nil {
		return nil, err
	}
	allowed, err := unmarshalJSON[[]string](m.AllowedResponsesJSON)
	if err != nil {
		return nil, err
	}
	prohibited, err := unmarshalJSON[[]string](m.ProhibitedResponsesJSON)
	if err != nil {
		return nil, err
	}

	return &domain.CDIRule{
		ID:                      m.ID,
		RuleID:                  m.RuleID,
		RuleName:                m.RuleName,
		RuleLayer:               domain.RuleLayer(m.RuleLayer),
		ClinicalCategory:        m.ClinicalCategory,
		ClinicalFamily:          m.ClinicalFamily,
		TriggerInEvidenceOnly:   m.TriggerInEvidenceOnly,
		TriggerKeywords:         trig,
		RequiredIndicators:      req,
		SupportingIndicators:    sup,
		ContradictoryIndicators: contra,
		DocumentationRequired:   docReq,
		ExclusionCriteria:       excl,
		QueryThreshold:          m.QueryThreshold,
		GapType:                 domain.GapType(m.GapType),
		QueryType:               domain.QueryType(m.QueryType),
		AllowedResponses:        allowed,
		ProhibitedResponses:     prohibited,
		QueryTemplate:           m.QueryTemplate,
		HumanReviewRequired:     m.HumanReviewRequired,
		Priority:                domain.Priority(m.Priority),
		RuleVersion:             m.RuleVersion,
		GuidelineSource:         m.GuidelineSource,
		EffectiveDate:           m.EffectiveDate,
		Active:                  m.Active,
	}, nil
}

func queryToModel(q *domain.PhysicianQuery) (*PhysicianQueryModel, error) {
	opts, err := marshalJSON(q.Options)
	if err != nil {
		return nil, err
	}
	comp, err := marshalJSON(q.ComplianceResult)
	if err != nil {
		return nil, err
	}
	return &PhysicianQueryModel{
		ID:                     q.ID,
		OwnerUserID:            q.OwnerUserID,
		AuditID:                q.AuditID,
		RuleID:                 q.RuleID,
		ClinicalFamily:         q.ClinicalFamily,
		RuleVersion:            q.RuleVersion,
		GuidelineSource:        q.GuidelineSource,
		DocumentationIssue:     q.DocumentationIssue,
		ClinicalEvidenceSource: q.ClinicalEvidenceAndSource,
		NonleadingQueryText:    q.NonleadingQueryText,
		QueryType:              string(q.QueryType),
		OptionsJSON:            opts,
		Status:                 string(q.Status),
		ComplianceResultJSON:   comp,
		CDIReviewer:            q.CDIReviewer,
		CDIReviewNotes:         q.CDIReviewNotes,
		ProviderResponse:       q.ProviderResponse,
		ProviderResponseAt:     q.ProviderResponseAt,
		CreatedAt:              q.CreatedAt,
		UpdatedAt:              q.UpdatedAt,
	}, nil
}

func queryToDomain(m *PhysicianQueryModel) (*domain.PhysicianQuery, error) {
	opts, err := unmarshalJSON[[]domain.QueryOption](m.OptionsJSON)
	if err != nil {
		return nil, err
	}
	comp, err := unmarshalJSON[domain.ComplianceCheckResult](m.ComplianceResultJSON)
	if err != nil {
		return nil, err
	}
	return &domain.PhysicianQuery{
		ID:                        m.ID,
		OwnerUserID:               m.OwnerUserID,
		AuditID:                   m.AuditID,
		RuleID:                    m.RuleID,
		ClinicalFamily:            m.ClinicalFamily,
		RuleVersion:               m.RuleVersion,
		GuidelineSource:           m.GuidelineSource,
		DocumentationIssue:        m.DocumentationIssue,
		ClinicalEvidenceAndSource: m.ClinicalEvidenceSource,
		NonleadingQueryText:       m.NonleadingQueryText,
		QueryType:                 domain.QueryType(m.QueryType),
		Options:                   opts,
		Status:                    domain.QueryStatus(m.Status),
		ComplianceResult:          comp,
		CDIReviewer:               m.CDIReviewer,
		CDIReviewNotes:            m.CDIReviewNotes,
		ProviderResponse:          m.ProviderResponse,
		ProviderResponseAt:        m.ProviderResponseAt,
		CreatedAt:                 m.CreatedAt,
		UpdatedAt:                 m.UpdatedAt,
	}, nil
}

func guidelineToModel(g *domain.GuidelineReference) (*GuidelineModel, error) {
	keys, err := marshalJSON(g.KeyRules)
	if err != nil {
		return nil, err
	}
	trigs, err := marshalJSON(g.CDITriggers)
	if err != nil {
		return nil, err
	}
	return &GuidelineModel{
		ID:              g.ID,
		SectionCode:     g.SectionCode,
		Title:           g.Title,
		FiscalYear:      g.FiscalYear,
		EffectivePeriod: g.EffectivePeriod,
		PageRange:       g.PageRange,
		Summary:         g.Summary,
		KeyRulesJSON:    keys,
		CDITriggersJSON: trigs,
	}, nil
}

func guidelineToDomain(m *GuidelineModel) (*domain.GuidelineReference, error) {
	keys, err := unmarshalJSON[[]string](m.KeyRulesJSON)
	if err != nil {
		return nil, err
	}
	trigs, err := unmarshalJSON[[]string](m.CDITriggersJSON)
	if err != nil {
		return nil, err
	}
	return &domain.GuidelineReference{
		ID:              m.ID,
		SectionCode:     m.SectionCode,
		Title:           m.Title,
		FiscalYear:      m.FiscalYear,
		EffectivePeriod: m.EffectivePeriod,
		PageRange:       m.PageRange,
		Summary:         m.Summary,
		KeyRules:        keys,
		CDITriggers:     trigs,
	}, nil
}
