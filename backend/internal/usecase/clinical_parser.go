package usecase

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/otbeta/cdi-platform/internal/domain"
)

var (
	reLVEF             = regexp.MustCompile(`(?i)\b(?:lv)?ef\b[^0-9]{0,14}(\d{1,2}(?:\.\d+)?)\s*%?`)
	reCreatinine       = regexp.MustCompile(`(?i)\b(?:creatinine|cr)\b[^0-9]{0,14}(\d+(?:\.\d+)?)`)
	reBaselineCr       = regexp.MustCompile(`(?i)\bbaseline(?:\s+(?:creatinine|cr))?[^0-9]{0,12}(\d+(?:\.\d+)?)`)
	reLactate          = regexp.MustCompile(`(?i)\blactate\b[^0-9]{0,12}(\d+(?:\.\d+)?)`)
	reBNP              = regexp.MustCompile(`(?i)\b(?:nt-?pro)?bnp\b[^0-9]{0,12}([0-9][0-9,]*(?:\.\d+)?)`)
	reABGpH            = regexp.MustCompile(`(?i)\bph\b[^0-9]{0,8}(\d\.\d{1,2})`)
	rePaCO2            = regexp.MustCompile(`(?i)\bpaco2\b[^0-9]{0,10}(\d{2,3}(?:\.\d+)?)`)
	rePaO2             = regexp.MustCompile(`(?i)\bpao2\b[^0-9]{0,10}(\d{2,3}(?:\.\d+)?)`)
	reBMI              = regexp.MustCompile(`(?i)\bbmi\b[^0-9]{0,10}(\d{2}(?:\.\d+)?)`)
	reWeightLossPct    = regexp.MustCompile(`(?i)(\d{1,2}(?:\.\d+)?)\s*%\s*(?:unintentional\s+)?weight\s+loss`)
	reHgb              = regexp.MustCompile(`(?i)\b(?:hgb|hemoglobin)\b[^0-9]{0,12}(\d+(?:\.\d+)?)`)
	reWBC              = regexp.MustCompile(`(?i)\bwbc\b[^0-9]{0,12}(\d+(?:\.\d+)?)`)
	rePlatelets        = regexp.MustCompile(`(?i)\b(?:plt|platelets?)\b[^0-9]{0,12}([0-9][0-9,]*(?:\.\d+)?)`)
	reINR              = regexp.MustCompile(`(?i)\binr\b[^0-9]{0,10}(\d+(?:\.\d+)?)`)
	reSodium           = regexp.MustCompile(`(?i)\b(?:na|sodium)\b[^0-9]{0,10}(\d{3}(?:\.\d+)?)`)
	rePotassium        = regexp.MustCompile(`(?i)\b(?:k|potassium)\b[^0-9]{0,10}(\d(?:\.\d+)?)`)
	clauseSplitter     = regexp.MustCompile(`[.;\n]+`)
	negationIndicators = []string{
		"no evidence of ",
		"ruled out ",
		"rule out ",
		"negative for ",
		"denies ",
		"without evidence of ",
		"no acute ",
		"not consistent with ",
	}
)

// ExtractClinicalMetrics parses structured quantitative biomarkers from encounter clinical sources.
func ExtractClinicalMetrics(audit *domain.CDIAudit) domain.ClinicalMetrics {
	var m domain.ClinicalMetrics
	if audit == nil {
		return m
	}

	cardiacText := audit.CardiacRespiratory.EchocardiogramEF + " " + audit.PhysicianDocs.DailyProgressNotes + " " + audit.HistoryAndPhysical.HistoryAndPhysical
	if val, ok := parseFirstFloat(reLVEF, cardiacText); ok && val >= 5 && val <= 85 {
		m.HasLVEF = true
		m.LVEFPercent = val
		switch {
		case val <= 40:
			m.HFPhenotypeHint = "HFrEF (LVEF <= 40%)"
		case val < 50:
			m.HFPhenotypeHint = "HFmrEF (LVEF 41-49%)"
		default:
			m.HFPhenotypeHint = "HFpEF (LVEF >= 50%)"
		}
	}

	renalText := audit.LaboratoryResults.CMPOrBMP + " " + audit.LaboratoryResults.OtherLabsAndTrends + " " + audit.PhysicianDocs.DailyProgressNotes
	crValues := parseAllFloats(reCreatinine, renalText)
	if len(crValues) > 0 {
		m.HasCreatinine = true
		m.CreatinineCurrent = crValues[len(crValues)-1]
	}
	if base, ok := parseFirstFloat(reBaselineCr, renalText); ok {
		m.CreatinineBaseline = base
	} else if len(crValues) >= 2 {
		// Infer serial baseline from earliest/lowest creatinine when multiple values are charted
		minCr := crValues[0]
		for _, v := range crValues[1 : len(crValues)-1] {
			if v < minCr {
				minCr = v
			}
		}
		m.CreatinineBaseline = minCr
	}
	if m.HasCreatinine && m.CreatinineBaseline > 0 {
		m.CreatinineDelta = m.CreatinineCurrent - m.CreatinineBaseline
		if m.CreatinineDelta >= 0.3 || m.CreatinineCurrent >= m.CreatinineBaseline*1.5 {
			m.IsAKIByKDIGO = true
		}
	}

	if val, ok := parseFirstFloat(reLactate, audit.LaboratoryResults.Lactate+" "+audit.LaboratoryResults.OtherLabsAndTrends); ok && val >= 0.2 && val <= 30 {
		m.HasLactate = true
		m.Lactate = val
	}

	if val, ok := parseFirstFloat(reBNP, audit.LaboratoryResults.TroponinOrBNP+" "+audit.LaboratoryResults.OtherLabsAndTrends); ok {
		m.HasBNP = true
		m.BNP = val
	}

	abgText := audit.LaboratoryResults.ABGOrVBG + " " + audit.CardiacRespiratory.OxygenRequirements
	if val, ok := parseFirstFloat(reABGpH, abgText); ok {
		m.HasABG = true
		m.ABGpH = val
	}
	if val, ok := parseFirstFloat(rePaCO2, abgText); ok {
		m.HasABG = true
		m.PaCO2 = val
	}
	if val, ok := parseFirstFloat(rePaO2, abgText); ok {
		m.HasABG = true
		m.PaO2 = val
	}

	nutrText := audit.Interdisciplinary.NutritionMalnutrition + " " + audit.HistoryAndPhysical.PhysicalExamination
	if val, ok := parseFirstFloat(reBMI, nutrText); ok && val >= 10 && val <= 85 {
		m.HasBMI = true
		m.BMI = val
	}
	if val, ok := parseFirstFloat(reWeightLossPct, nutrText); ok {
		m.WeightLossPct = val
	}

	cbcText := audit.LaboratoryResults.CBC + " " + audit.LaboratoryResults.OtherLabsAndTrends + " " + audit.PhysicianDocs.DailyProgressNotes
	if hgbVals := parseAllFloats(reHgb, cbcText); len(hgbVals) > 0 && hgbVals[0] >= 2 && hgbVals[0] <= 22 {
		m.HasHgb = true
		m.Hgb = hgbVals[0]
		if len(hgbVals) >= 2 && hgbVals[len(hgbVals)-1] >= 2 && hgbVals[len(hgbVals)-1] <= 22 {
			m.HgbBaseline = hgbVals[len(hgbVals)-1]
		}
	}
	if val, ok := parseFirstFloat(reWBC, cbcText); ok && val >= 0.1 && val <= 200 {
		m.HasWBC = true
		m.WBC = val
	}
	if val, ok := parseFirstFloat(rePlatelets, cbcText); ok && val >= 5 && val <= 2000 {
		m.HasPlatelets = true
		m.Platelets = val
	}
	coagText := audit.LaboratoryResults.Coagulation + " " + audit.LaboratoryResults.OtherLabsAndTrends
	if val, ok := parseFirstFloat(reINR, coagText); ok && val >= 0.5 && val <= 15 {
		m.HasINR = true
		m.INR = val
	}
	if val, ok := parseFirstFloat(reSodium, renalText); ok && val >= 100 && val <= 180 {
		m.HasSodium = true
		m.Sodium = val
	}
	if val, ok := parseFirstFloat(rePotassium, renalText); ok && val >= 1.5 && val <= 9.5 {
		m.HasPotassium = true
		m.Potassium = val
	}

	return m
}

func parseFirstFloat(re *regexp.Regexp, text string) (float64, bool) {
	matches := re.FindStringSubmatch(text)
	if len(matches) < 2 {
		return 0, false
	}
	clean := strings.ReplaceAll(matches[1], ",", "")
	v, err := strconv.ParseFloat(clean, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

func parseAllFloats(re *regexp.Regexp, text string) []float64 {
	all := re.FindAllStringSubmatch(text, -1)
	out := make([]float64, 0, len(all))
	for _, matches := range all {
		if len(matches) < 2 {
			continue
		}
		clean := strings.ReplaceAll(matches[1], ",", "")
		if v, err := strconv.ParseFloat(clean, 64); err == nil {
			out = append(out, v)
		}
	}
	return out
}

// isKeywordAffirmedInText returns true if keyword appears in at least one non-negated clause.
func isKeywordAffirmedInText(text, keywordLower string) bool {
	textLower := strings.ToLower(text)
	if !strings.Contains(textLower, keywordLower) {
		return false
	}
	clauses := clauseSplitter.Split(textLower, -1)
	for _, clause := range clauses {
		idx := strings.Index(clause, keywordLower)
		if idx == -1 {
			continue
		}
		prefix := clause[:idx]
		// Check trailing negation window immediately preceding the keyword in the same clause
		if len(prefix) > 48 {
			prefix = prefix[len(prefix)-48:]
		}
		if hasNegationPrefix(prefix) ||
			strings.Contains(clause, keywordLower+" ruled out") ||
			strings.Contains(clause, keywordLower+" negative") ||
			strings.Contains(clause, keywordLower+" absent") {
			continue
		}
		return true
	}
	return false
}

func hasNegationPrefix(prefix string) bool {
	for _, neg := range negationIndicators {
		if strings.Contains(prefix, neg) {
			return true
		}
	}
	// Exact leading/preceding "no <term>" or "not <term>" without falsely catching "hypertension"
	if strings.HasSuffix(prefix, "no ") || strings.HasSuffix(prefix, "not ") || strings.HasSuffix(prefix, "without ") {
		return true
	}
	return false
}
