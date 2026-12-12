package domain

// GuidelineReference indexes FY 2027 ICD-10-CM Official Guidelines sections used by the rules engine.
type GuidelineReference struct {
	ID              string   `json:"id"`
	SectionCode     string   `json:"sectionCode"`
	Title           string   `json:"title"`
	FiscalYear      string   `json:"fiscalYear"`
	EffectivePeriod string   `json:"effectivePeriod"`
	PageRange       string   `json:"pageRange"`
	Summary         string   `json:"summary"`
	KeyRules        []string `json:"keyRules"`
	CDITriggers     []string `json:"cdiTriggers"`
}
