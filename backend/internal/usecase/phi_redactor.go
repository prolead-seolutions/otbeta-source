package usecase

import (
	"regexp"
	"strings"
)

var (
	reRedactedSSN     = regexp.MustCompile(`\b\d{3}-\d{2}-\d{4}\b`)
	reRedactedPhone   = regexp.MustCompile(`\b(?:\+?1[-.\s]?)?\(?\d{3}\)?[-.\s]\d{3}[-.\s]\d{4}\b`)
	reRedactedEmail   = regexp.MustCompile(`[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}`)
	reRedactedMRN     = regexp.MustCompile(`(?i)\b(?:mrn|medical record(?: number|#)?|acct|account)\s*[:#]?\s*[a-z0-9\-]{4,16}\b`)
	reRedactedDOB     = regexp.MustCompile(`(?i)\b(?:dob|date of birth|born)\s*[:#]?\s*\d{1,4}[/\-]\d{1,2}[/\-]\d{1,4}\b`)
	reRedactedSvcDate = regexp.MustCompile(`(?i)\b(?:dos|date of service|admitted(?: on)?|admission date|discharged(?: on)?|discharge date|visit date)\s*[:#]?\s*\d{1,4}[/\-]\d{1,2}[/\-]\d{1,4}\b`)
	reRedactedName    = regexp.MustCompile(`(?i)\b(?:patient name|patient)\s*:\s*[A-Z][a-z]+(?:\s+[A-Z][a-z]+){1,2}`)
	reRedactedAddress = regexp.MustCompile(`(?i)\b\d{1,5}\s+[A-Z0-9][a-zA-Z0-9.\s]{2,30}\s+(?:Street|St|Avenue|Ave|Road|Rd|Boulevard|Blvd|Drive|Dr|Lane|Ln|Way|Court|Ct)\.?\b`)
	reRedactedZip     = regexp.MustCompile(`(?i)\b(?:zip(?:\s*code)?\s*[:#]?\s*\d{5}(?:-\d{4})?|[A-Z]{2}\s+\d{5}(?:-\d{4})?)\b`)
	reRedactedAge90   = regexp.MustCompile(`(?i)\b(?:age\s*[:#]?\s*(?:9\d|1\d\d)|(?:9\d|1\d\d)[-\s]*(?:year|yr|y/o|yo)\b)`)
	reRedactedURL     = regexp.MustCompile(`https?://[^\s<>"{}|\\^` + "`" + `\[\]]+`)
	reRedactedIPv4    = regexp.MustCompile(`\b(?:25[0-5]|2[0-4]\d|1?\d?\d)(?:\.(?:25[0-5]|2[0-4]\d|1?\d?\d)){3}\b`)
)

// RedactSafeHarborPHI strips direct HIPAA Safe Harbor identifiers prior to external AI inference.
func RedactSafeHarborPHI(raw string) (string, int) {
	if strings.TrimSpace(raw) == "" {
		return raw, 0
	}
	count := 0
	replaceWith := func(re *regexp.Regexp, s, placeholder string) string {
		matches := re.FindAllStringIndex(s, -1)
		count += len(matches)
		return re.ReplaceAllString(s, placeholder)
	}

	out := raw
	out = replaceWith(reRedactedSSN, out, "[REDACTED_SSN]")
	out = replaceWith(reRedactedPhone, out, "[REDACTED_PHONE]")
	out = replaceWith(reRedactedEmail, out, "[REDACTED_EMAIL]")
	out = replaceWith(reRedactedMRN, out, "[REDACTED_MRN]")
	out = replaceWith(reRedactedDOB, out, "[REDACTED_DOB]")
	out = replaceWith(reRedactedSvcDate, out, "[REDACTED_DATE]")
	out = replaceWith(reRedactedName, out, "Patient: [REDACTED_NAME]")
	out = replaceWith(reRedactedAddress, out, "[REDACTED_ADDRESS]")
	out = replaceWith(reRedactedZip, out, "[REDACTED_ZIP]")
	out = replaceWith(reRedactedAge90, out, "[REDACTED_AGE_90_PLUS]")
	out = replaceWith(reRedactedURL, out, "[REDACTED_URL]")
	out = replaceWith(reRedactedIPv4, out, "[REDACTED_IP]")
	return out, count
}
