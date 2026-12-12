package usecase

import (
	"strings"
	"time"

	"github.com/otbeta/cdi-platform/internal/domain"
)

// ComplianceFirewall enforces AHIMA/ACDIS compliant query practice and CMS FY 2027 rules.
type ComplianceFirewall struct {
	leadingPhrases       []string
	reimbursementPhrases []string
}

// NewComplianceFirewall constructs a ComplianceFirewall with deterministic guardrails.
func NewComplianceFirewall() *ComplianceFirewall {
	return &ComplianceFirewall{
		leadingPhrases: []string{
			"please confirm the patient has",
			"please document that the patient has",
			"can you confirm sepsis",
			"please agree with",
			"obviously has",
			"must be coded as",
			"please change diagnosis to",
			"only select",
			"recommend diagnosing",
			"do you agree that this is",
		},
		reimbursementPhrases: []string{
			"drg",
			"ms-drg",
			"reimbursement",
			"revenue",
			"higher weight",
			"capture mcc",
			"capture cc",
			"financial impact",
			"optimize payment",
			"upgrade code",
			"billing impact",
		},
	}
}

// CheckQuery validates a proposed query against all 8 compliance firewall checks.
func (f *ComplianceFirewall) CheckQuery(
	query domain.PhysicianQuery,
	eval *domain.RuleEvaluationResult,
	existingQueries []domain.PhysicianQuery,
) domain.ComplianceCheckResult {
	violations := make([]domain.ComplianceViolation, 0)
	textLower := strings.ToLower(query.NonleadingQueryText)

	// 1. Leading query detection
	for _, phrase := range f.leadingPhrases {
		if strings.Contains(textLower, phrase) {
			violations = append(violations, domain.ComplianceViolation{
				Code:            "LEADING_QUERY_DETECTED",
				Severity:        "block",
				RuleReference:   "AHIMA/ACDIS Practice Brief: Nonleading Query Standard",
				Message:         "Query contains leading language directing the provider toward a predetermined diagnosis.",
				MatchedFragment: phrase,
			})
		}
	}

	// 2. Reimbursement-driven language detection
	for _, phrase := range f.reimbursementPhrases {
		if containsWordOrPhrase(textLower, phrase) {
			violations = append(violations, domain.ComplianceViolation{
				Code:            "REIMBURSEMENT_LANGUAGE_DETECTED",
				Severity:        "block",
				RuleReference:   "AHIMA/ACDIS: Reimbursement impact must never be cited in queries",
				Message:         "Query mentions reimbursement, DRG, or financial capture terminology.",
				MatchedFragment: phrase,
			})
		}
	}

	// 3. Unsupported diagnosis / insufficient clinical evidence detection
	if strings.TrimSpace(query.ClinicalEvidenceAndSource) == "" {
		violations = append(violations, domain.ComplianceViolation{
			Code:          "INSUFFICIENT_EVIDENCE",
			Severity:      "block",
			RuleReference: "FY 2027 ICD-10-CM Intro & AHIMA/ACDIS Clinical Indicator Mandate",
			Message:       "Query must cite specific clinical indicators and their medical record provenance.",
		})
	}
	if eval != nil && len(eval.SupportingMatches) == 0 && len(eval.DocumentationPresent) == 0 {
		violations = append(violations, domain.ComplianceViolation{
			Code:          "UNSUPPORTED_DIAGNOSIS_OPPORTUNITY",
			Severity:      "block",
			RuleReference: "FY 2027 Sec. I.A.19 & III.B",
			Message:       "Rule evaluation found zero supporting clinical indicators in the chart.",
		})
	}

	// 4. Permitted response options check ("Other" and "Unable to determine")
	if query.QueryType == domain.QueryTypeMultipleChoice {
		hasOther := false
		hasUnable := false
		for _, opt := range query.Options {
			l := strings.ToLower(opt.Label)
			if strings.Contains(l, "other") {
				hasOther = true
			}
			if strings.Contains(l, "unable to determine") || strings.Contains(l, "clinically undetermined") {
				hasUnable = true
			}
			// 5. Unsupported option detection (non-escape options must be relevant and backed by chart evidence)
			if !opt.IsEscapeOption && strings.TrimSpace(opt.Label) == "" {
				violations = append(violations, domain.ComplianceViolation{
					Code:          "EMPTY_QUERY_OPTION",
					Severity:      "block",
					RuleReference: "AHIMA/ACDIS: Clinically relevant options required",
					Message:       "Multiple-choice option has an empty label.",
				})
			}
			if !opt.IsEscapeOption && strings.TrimSpace(opt.EvidenceCitation) == "" && strings.TrimSpace(query.ClinicalEvidenceAndSource) == "" {
				violations = append(violations, domain.ComplianceViolation{
					Code:            "UNSUPPORTED_QUERY_OPTION",
					Severity:        "block",
					RuleReference:   "AHIMA/ACDIS: Every multiple-choice option must be supported by chart evidence",
					Message:         "Multiple-choice option lacks supporting medical record evidence citation.",
					MatchedFragment: opt.Label,
				})
			}
		}
		if !hasOther || !hasUnable {
			violations = append(violations, domain.ComplianceViolation{
				Code:          "MISSING_ESCAPE_OPTIONS",
				Severity:      "block",
				RuleReference: "AHIMA/ACDIS Multiple-Choice Query Requirement",
				Message:       "Multiple-choice queries must include both an 'Other' option and a 'Clinically unable to determine' option.",
			})
		}
	}

	// 6. Duplicate query suppression (exact ruleId OR overlapping clinical condition family)
	for _, existing := range existingQueries {
		if existing.ID != "" && existing.ID == query.ID {
			continue
		}
		isOpenOrAnswered := existing.Status == domain.QueryStatusPendingCDIReview ||
			existing.Status == domain.QueryStatusApproved ||
			existing.Status == domain.QueryStatusSentToProvider ||
			existing.Status == domain.QueryStatusAnswered
		if !isOpenOrAnswered {
			continue
		}
		sameRule := existing.RuleID == query.RuleID
		sameFamily := query.ClinicalFamily != "" && existing.ClinicalFamily != "" &&
			strings.EqualFold(existing.ClinicalFamily, query.ClinicalFamily)
		if sameRule || sameFamily {
			violations = append(violations, domain.ComplianceViolation{
				Code:          "DUPLICATE_QUERY_SUPPRESSED",
				Severity:      "block",
				RuleReference: "CDI_Algorythm Compliance Firewall: Condition-Family Duplicate Suppression",
				Message:       "An active or answered query already exists for rule/family " + query.RuleID + " on this encounter.",
			})
			break
		}
	}

	// 7. Conflicting evidence escalation check
	hasManualReviewFlag := false
	if eval != nil && len(eval.ContradictoryMatches) > 0 {
		hasManualReviewFlag = true
		violations = append(violations, domain.ComplianceViolation{
			Code:          "CONFLICTING_CLINICAL_EVIDENCE",
			Severity:      "warning",
			RuleReference: "FY 2027 Sec. I.A.19 & I.B.14: Conflicting documentation requires CDI review",
			Message:       "Contradictory clinical evidence detected; routed for CDI manual reconciliation before provider outreach.",
		})
	}

	// 8. Historical-data misuse check
	if eval != nil && eval.GapType == domain.GapActiveVsHistorical && len(eval.SupportingMatches) == 0 {
		violations = append(violations, domain.ComplianceViolation{
			Code:          "HISTORICAL_DATA_MISUSE",
			Severity:      "block",
			RuleReference: "FY 2027 Sec. III.A: Resolved previous conditions with no current bearing are excluded",
			Message:       "Historical condition has no documented active evaluation, treatment, or monitoring.",
		})
	}

	hasBlocker := false
	for _, v := range violations {
		if v.Severity == "block" {
			hasBlocker = true
			break
		}
	}

	decision := domain.FirewallPass
	if hasBlocker {
		decision = domain.FirewallBlock
	} else if hasManualReviewFlag {
		decision = domain.FirewallManualReview
	}

	return domain.ComplianceCheckResult{
		Passed:           !hasBlocker,
		FirewallDecision: decision,
		Violations:       violations,
		CheckedAt:        time.Now().UTC(),
	}
}

func containsWordOrPhrase(haystack, needle string) bool {
	if strings.Contains(needle, " ") || strings.Contains(needle, "-") {
		return strings.Contains(haystack, needle)
	}
	tokens := strings.FieldsFunc(haystack, func(r rune) bool {
		return !(r >= 'a' && r <= 'z') && !(r >= '0' && r <= '9') && r != '-'
	})
	for _, tok := range tokens {
		if tok == needle {
			return true
		}
	}
	return false
}
