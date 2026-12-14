package aiadapter

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/otbeta/cdi-platform/internal/domain"
)

// MultiProviderAIAdapter supports offline deterministic NLP, Google Gemini, OpenAI-compatible, and local Ollama.
type MultiProviderAIAdapter struct {
	mode       string
	apiKey     string
	model      string
	baseURL    string
	httpClient *http.Client
}

func NewMultiProviderAIAdapter(mode, apiKey, model, baseURL string) *MultiProviderAIAdapter {
	m := strings.ToLower(strings.TrimSpace(mode))
	if m == "" {
		m = "offline"
	}
	if model == "" {
		switch m {
		case "gemini":
			model = "gemini-2.5-flash"
		case "ollama":
			model = "llama3.1"
		default:
			model = "gpt-4o-mini"
		}
	}
	if baseURL == "" {
		switch m {
		case "gemini":
			baseURL = "https://generativelanguage.googleapis.com"
		case "ollama":
			baseURL = "http://localhost:11434"
		default:
			baseURL = "https://api.openai.com"
		}
	}
	return &MultiProviderAIAdapter{
		mode:       m,
		apiKey:     strings.TrimSpace(apiKey),
		model:      model,
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{Timeout: 25 * time.Second},
	}
}

func (a *MultiProviderAIAdapter) ProviderMode() string {
	return a.mode
}

// ExtractChartFromImage transcribes clinical text from an uploaded image using Vision LLM or local Tesseract OCR.
func (a *MultiProviderAIAdapter) ExtractChartFromImage(ctx context.Context, imageBytes []byte, mimeType string) (string, error) {
	if len(imageBytes) == 0 {
		return "", fmt.Errorf("empty image payload")
	}
	if strings.TrimSpace(mimeType) == "" {
		mimeType = "image/png"
	}

	const clinicalOCRPrompt = "You are a high-precision clinical OCR transcription engine. " +
		"Transcribe EVERY visible clinical word, lab value, unit, decimal point, vital sign, imaging finding, medication, and provider diagnosis verbatim from this medical record image. " +
		"Preserve section headings (e.g., Chief Complaint:, HPI:, Assessment & Plan:, Labs:, CMP:, CBC:, ABG:, Lactate:, BNP:, Cultures:, Radiology:, Echocardiogram:, Medications:) " +
		"and format tabular lab rows as 'TestName: Value Unit (Ref/Flag)'. Do NOT summarize or omit numbers. Output plain text only."

	if a.mode == "gemini" && a.apiKey != "" {
		b64 := base64.StdEncoding.EncodeToString(imageBytes)
		url := fmt.Sprintf("%s/v1beta/models/%s:generateContent?key=%s", a.baseURL, a.model, a.apiKey)
		body, _ := json.Marshal(map[string]any{
			"contents": []map[string]any{
				{
					"parts": []map[string]any{
						{"text": clinicalOCRPrompt},
						{"inline_data": map[string]string{"mime_type": mimeType, "data": b64}},
					},
				},
			},
			"generationConfig": map[string]any{"temperature": 0.0},
		})
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
		if err == nil {
			req.Header.Set("Content-Type", "application/json")
			if resp, err := a.httpClient.Do(req); err == nil {
				defer resp.Body.Close()
				if resp.StatusCode < 300 {
					var gemResp struct {
						Candidates []struct {
							Content struct {
								Parts []struct {
									Text string `json:"text"`
								} `json:"parts"`
							} `json:"content"`
						} `json:"candidates"`
					}
					if err := json.NewDecoder(resp.Body).Decode(&gemResp); err == nil &&
						len(gemResp.Candidates) > 0 && len(gemResp.Candidates[0].Content.Parts) > 0 {
						return strings.TrimSpace(gemResp.Candidates[0].Content.Parts[0].Text), nil
					}
				}
			}
		}
	}

	if a.mode == "openai" && a.apiKey != "" {
		b64 := base64.StdEncoding.EncodeToString(imageBytes)
		dataURL := fmt.Sprintf("data:%s;base64,%s", mimeType, b64)
		url := fmt.Sprintf("%s/v1/chat/completions", a.baseURL)
		body, _ := json.Marshal(map[string]any{
			"model": a.model,
			"messages": []map[string]any{
				{
					"role": "user",
					"content": []map[string]any{
						{"type": "text", "text": clinicalOCRPrompt},
						{"type": "image_url", "image_url": map[string]string{"url": dataURL}},
					},
				},
			},
			"temperature": 0.0,
		})
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
		if err == nil {
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+a.apiKey)
			if resp, err := a.httpClient.Do(req); err == nil {
				defer resp.Body.Close()
				if resp.StatusCode < 300 {
					var oaResp struct {
						Choices []struct {
							Message struct {
								Content string `json:"content"`
							} `json:"message"`
						} `json:"choices"`
					}
					if err := json.NewDecoder(resp.Body).Decode(&oaResp); err == nil && len(oaResp.Choices) > 0 {
						return strings.TrimSpace(oaResp.Choices[0].Message.Content), nil
					}
				}
			}
		}
	}

	// Local offline fallback via Tesseract OCR CLI if installed
	tesseractPath, err := exec.LookPath("tesseract")
	if err != nil {
		return "", fmt.Errorf("offline OCR requires tesseract-ocr installed on the server, or configure CDI_AI_PROVIDER=gemini/openai with an API key")
	}

	ext := ".png"
	switch {
	case strings.Contains(mimeType, "jpeg"), strings.Contains(mimeType, "jpg"):
		ext = ".jpg"
	case strings.Contains(mimeType, "webp"):
		ext = ".webp"
	case strings.Contains(mimeType, "tiff"):
		ext = ".tif"
	}

	tmpFile, err := os.CreateTemp("", "cdi-ocr-*"+ext)
	if err != nil {
		return "", err
	}
	tmpPath := tmpFile.Name()
	defer os.Remove(tmpPath)

	if _, err := tmpFile.Write(imageBytes); err != nil {
		_ = tmpFile.Close()
		return "", err
	}
	_ = tmpFile.Close()

	// Run Tesseract with LSTM (--oem 1), automatic page segmentation (--psm 3) for multi-column clinical forms,
	// 300 DPI hint, and preserved interword spacing for lab tables; fall back to --psm 6 if empty.
	cmd := exec.CommandContext(ctx, tesseractPath, tmpPath, "stdout", "--oem", "1", "--psm", "3", "--dpi", "300", "-c", "preserve_interword_spaces=1")
	outBytes, err := cmd.Output()
	if err != nil || strings.TrimSpace(string(outBytes)) == "" {
		cmdFallback := exec.CommandContext(ctx, tesseractPath, tmpPath, "stdout", "--oem", "1", "--psm", "6", "--dpi", "300")
		if fbBytes, fbErr := cmdFallback.Output(); fbErr == nil && strings.TrimSpace(string(fbBytes)) != "" {
			outBytes = fbBytes
			err = nil
		}
	}
	if err != nil {
		return "", fmt.Errorf("tesseract OCR failed: %w", err)
	}
	return strings.TrimSpace(string(outBytes)), nil
}

func (a *MultiProviderAIAdapter) ExtractStructuredChart(ctx context.Context, redactedText string) (*domain.StructuredExtractionOutput, error) {
	if a.mode != "offline" && (a.apiKey != "" || a.mode == "ollama") {
		prompt := "You are a clinical documentation extraction assistant (NOT a diagnostician). " +
			"Extract only explicitly documented facts from the HIPAA-redacted clinical note into JSON matching keys: " +
			"chiefComplaint, edNotes, edDiagnoses, hpi, pastMedicalHistory, physicalExam, assessmentAndPlan, principalDiagnosis, secondaryDiagnoses, dischargeDiagnoses, labsSummary, lactate, troponinOrBnp, cultures, abgOrVbg, medications, antibiotics, radiologySummary, echocardiogramEf, respiratorySupport, nutritionAssessment. " +
			"Never infer an undocumented diagnosis. Clinical Note:\n" + redactedText

		if rawJSON, err := a.callStructuredLLM(ctx, prompt); err == nil {
			var parsed domain.StructuredExtractionOutput
			if err := json.Unmarshal([]byte(cleanJSONResponse(rawJSON)), &parsed); err == nil {
				parsed.ProviderMode = a.mode
				return &parsed, nil
			}
		}
	}

	return extractDeterministic(redactedText, a.mode), nil
}

func (a *MultiProviderAIAdapter) RefineNonleadingQuery(ctx context.Context, query domain.PhysicianQuery) (string, error) {
	if a.mode != "offline" && (a.apiKey != "" || a.mode == "ollama") {
		prompt := fmt.Sprintf(
			"Rewrite the following CDI physician query to be strictly nonleading, concise, neutral, and compliant with AHIMA/ACDIS guidelines. "+
				"NEVER suggest a diagnosis, NEVER mention DRG/CC/MCC/reimbursement. Return JSON {\"refinedQuery\":\"...\"}.\n"+
				"Clinical Evidence: %s\nCurrent Draft: %s",
			query.ClinicalEvidenceAndSource, query.NonleadingQueryText,
		)
		if rawJSON, err := a.callStructuredLLM(ctx, prompt); err == nil {
			var out struct {
				RefinedQuery string `json:"refinedQuery"`
			}
			if err := json.Unmarshal([]byte(rawJSON), &out); err == nil && strings.TrimSpace(out.RefinedQuery) != "" {
				return strings.TrimSpace(out.RefinedQuery), nil
			}
		}
	}

	// Deterministic neutral polish preserving evidence citations and nonleading inquiry frame
	return fmt.Sprintf(
		"Based on the documented clinical findings (%s), could you please clarify %s in the medical record using your clinical judgment (without assuming any specific diagnosis)?",
		strings.TrimSpace(query.ClinicalEvidenceAndSource),
		strings.TrimSpace(query.DocumentationIssue),
	), nil
}

func (a *MultiProviderAIAdapter) SynthesizeReportNarrative(ctx context.Context, report domain.CDIAuditReport) (*domain.NarrativeSynthesis, error) {
	if a.mode != "offline" && (a.apiKey != "" || a.mode == "ollama") {
		payload, _ := json.Marshal(report)
		prompt := "You are a senior Clinical Documentation Integrity (CDI) auditor writing an executive hospital audit report. " +
			"Return strictly valid JSON with keys {\"executiveSummary\",\"clinicalTimelineNarrative\",\"recommendationsNarrative\"} (all plain strings, no Markdown asterisks ** or *). " +
			"Write natural, concise, clinical prose strictly grounded in the verified facts below. " +
			"Do NOT use robotic key=value syntax (never write 'present=true' or 'valid=true') and do NOT invent ICD-10 codes, labs, or diagnoses not in the payload:\n" + string(payload)
		if rawJSON, err := a.callStructuredLLM(ctx, prompt); err == nil {
			var out domain.NarrativeSynthesis
			if err := json.Unmarshal([]byte(cleanJSONResponse(rawJSON)), &out); err == nil && strings.TrimSpace(out.ExecutiveSummary) != "" {
				out.ProviderMode = a.mode
				return &out, nil
			}
		}
	}

	candidates := 0
	manual := 0
	for _, g := range report.IdentifiedGaps {
		switch g.Outcome {
		case domain.OutcomeQueryCandidate:
			candidates++
		case domain.OutcomeManualReview:
			manual++
		}
	}
	codingStatus := "passed FY 2027 sequencing and POA checks"
	if !report.CodingValidation.Valid || len(report.CodingValidation.Issues) > 0 {
		codingStatus = fmt.Sprintf("flagged %d coding/POA consideration(s)", len(report.CodingValidation.Issues))
	}
	execSummary := fmt.Sprintf(
		"Encounter %s (MRN %s) completed FY 2027 CDI audit review. "+
			"The clinical rules engine evaluated %d rule(s), identifying %d compliant query candidate(s) and %d manual review item(s) across %d tracked physician query record(s). "+
			"Section 14 coding and POA review %s.",
		report.EncounterID, report.PatientMRN, len(report.IdentifiedGaps), candidates, manual,
		len(report.QueryGovernanceSummary), codingStatus,
	)

	m := report.ClinicalMetrics
	markerParts := make([]string, 0, 6)
	if m.HasLVEF {
		markerParts = append(markerParts, fmt.Sprintf("LVEF %.0f%% (%s)", m.LVEFPercent, m.HFPhenotypeHint))
	}
	if m.IsAKIByKDIGO {
		markerParts = append(markerParts, fmt.Sprintf("KDIGO AKI criteria met (Cr %.2f vs baseline %.2f mg/dL)", m.CreatinineCurrent, m.CreatinineBaseline))
	}
	if m.HasLactate {
		markerParts = append(markerParts, fmt.Sprintf("Lactate %.2f mmol/L", m.Lactate))
	}
	if m.HasBNP {
		markerParts = append(markerParts, fmt.Sprintf("BNP %.0f pg/mL", m.BNP))
	}
	if m.HasABG {
		markerParts = append(markerParts, fmt.Sprintf("ABG pH %.2f / PaCO2 %.0f / PaO2 %.0f", m.ABGpH, m.PaCO2, m.PaO2))
	}
	if m.HasBMI {
		markerParts = append(markerParts, fmt.Sprintf("BMI %.1f kg/m2", m.BMI))
	}
	timelineNarr := "No quantitative clinical biomarkers were extracted from the chart."
	if len(markerParts) > 0 {
		timelineNarr = "Key quantitative clinical markers identified in the record: " + strings.Join(markerParts, "; ") + "."
	}

	recs := make([]string, 0)
	for _, g := range report.IdentifiedGaps {
		if g.Outcome == domain.OutcomeQueryCandidate || g.Outcome == domain.OutcomeManualReview {
			recs = append(recs, fmt.Sprintf("- %s: %s (Ref: %s)", g.RuleName, g.DocumentationGap, g.GuidelineSource))
		}
	}
	for _, iss := range report.CodingValidation.Issues {
		recs = append(recs, fmt.Sprintf("- Coding [%s] %s: %s (Ref: %s)", strings.ToUpper(string(iss.Severity)), iss.Code, iss.Message, iss.GuidelineSection))
	}
	if len(recs) == 0 {
		recs = append(recs, "- Documentation and coding satisfy FY 2027 ICD-10-CM specificity and POA requirements.")
	}

	return &domain.NarrativeSynthesis{
		ProviderMode:              a.mode,
		ExecutiveSummary:          execSummary,
		ClinicalTimelineNarrative: timelineNarr,
		RecommendationsNarrative:  strings.Join(recs, "\n"),
	}, nil
}

func cleanJSONResponse(raw string) string {
	s := strings.TrimSpace(raw)
	if strings.HasPrefix(s, "```") {
		if idx := strings.Index(s, "\n"); idx != -1 {
			s = s[idx+1:]
		}
		s = strings.TrimSuffix(strings.TrimSpace(s), "```")
	}
	return strings.TrimSpace(s)
}

func (a *MultiProviderAIAdapter) callStructuredLLM(ctx context.Context, prompt string) (string, error) {
	if a.mode == "gemini" {
		url := fmt.Sprintf("%s/v1beta/models/%s:generateContent?key=%s", a.baseURL, a.model, a.apiKey)
		body, _ := json.Marshal(map[string]any{
			"contents": []map[string]any{
				{"parts": []map[string]string{{"text": prompt}}},
			},
			"generationConfig": map[string]any{
				"responseMimeType": "application/json",
				"temperature":      0.1,
			},
		})
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
		if err != nil {
			return "", err
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := a.httpClient.Do(req)
		if err != nil {
			return "", err
		}
		defer resp.Body.Close()
		if resp.StatusCode >= 300 {
			return "", fmt.Errorf("gemini returned status %d", resp.StatusCode)
		}
		var gemResp struct {
			Candidates []struct {
				Content struct {
					Parts []struct {
						Text string `json:"text"`
					} `json:"parts"`
				} `json:"content"`
			} `json:"candidates"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&gemResp); err != nil {
			return "", err
		}
		if len(gemResp.Candidates) == 0 || len(gemResp.Candidates[0].Content.Parts) == 0 {
			return "", fmt.Errorf("empty gemini response")
		}
		return gemResp.Candidates[0].Content.Parts[0].Text, nil
	}

	// OpenAI-compatible or local Ollama
	url := fmt.Sprintf("%s/v1/chat/completions", a.baseURL)
	body, _ := json.Marshal(map[string]any{
		"model": a.model,
		"messages": []map[string]string{
			{"role": "system", "content": "Respond strictly with valid JSON."},
			{"role": "user", "content": prompt},
		},
		"response_format": map[string]string{"type": "json_object"},
		"temperature":     0.1,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if a.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+a.apiKey)
	}
	resp, err := a.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("llm endpoint returned status %d", resp.StatusCode)
	}
	var oaiResp struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&oaiResp); err != nil {
		return "", err
	}
	if len(oaiResp.Choices) == 0 {
		return "", fmt.Errorf("empty llm response")
	}
	return oaiResp.Choices[0].Message.Content, nil
}

func extractDeterministic(text, mode string) *domain.StructuredExtractionOutput {
	out := &domain.StructuredExtractionOutput{
		ProviderMode:   mode + "_deterministic_fallback",
		ExtractedSpans: make([]domain.ExtractedFieldSpan, 0),
	}
	if mode == "offline" {
		out.ProviderMode = "offline_deterministic"
	}

	capture := func(section, field, labelPattern string, target *string) {
		re := regexp.MustCompile(`(?im)^\s*(?:` + labelPattern + `)\s*[:\-]\s*(.+)$`)
		matches := re.FindAllStringSubmatch(text, -1)
		if len(matches) == 0 {
			return
		}
		vals := make([]string, 0, len(matches))
		for _, m := range matches {
			if len(m) >= 2 {
				v := strings.TrimSpace(m[1])
				if v != "" {
					vals = append(vals, v)
					out.ExtractedSpans = append(out.ExtractedSpans, domain.ExtractedFieldSpan{
						Section:    section,
						Field:      field,
						Value:      v,
						QuoteSpan:  strings.TrimSpace(m[0]),
						Confidence: 0.92,
					})
				}
			}
		}
		if len(vals) > 0 {
			*target = strings.Join(vals, "\n")
		}
	}

	capture("Emergency Department", "chiefComplaint", `chief complaint|cc`, &out.ChiefComplaint)
	capture("Emergency Department", "edDiagnoses", `ed diagnosis|ed diagnoses`, &out.EDDiagnoses)
	capture("History & Physical", "hpi", `hpi|history of present illness`, &out.HPI)
	capture("History & Physical", "pastMedicalHistory", `pmh|past medical history|past medical and surgical history`, &out.PastMedicalHistory)
	capture("History & Physical", "physicalExam", `physical exam|pe`, &out.PhysicalExam)
	capture("History & Physical", "assessmentAndPlan", `assessment\s*(?:&|and)?\s*plan|a/p`, &out.AssessmentAndPlan)
	capture("Diagnoses", "principalDiagnosis", `principal diagnosis|admitting diagnosis|primary diagnosis`, &out.PrincipalDiagnosis)
	capture("Diagnoses", "secondaryDiagnoses", `secondary diagnoses|other diagnoses`, &out.SecondaryDiagnoses)
	capture("Diagnoses", "dischargeDiagnoses", `discharge diagnoses|discharge diagnosis`, &out.DischargeDiagnoses)
	capture("Laboratory Results", "labsSummary", `labs|cmp|bmp|renal panel`, &out.LabsSummary)
	capture("Laboratory Results", "lactate", `lactate`, &out.Lactate)
	capture("Laboratory Results", "troponinOrBnp", `bnp|nt-probnp|troponin`, &out.TroponinOrBNP)
	capture("Laboratory Results", "cultures", `cultures|microbiology`, &out.Cultures)
	capture("Laboratory Results", "abgOrVbg", `abg|vbg`, &out.ABGOrVBG)
	capture("Medications", "medications", `medications|meds`, &out.Medications)
	capture("Medications", "antibiotics", `antibiotics|abx`, &out.Antibiotics)
	capture("Radiology", "radiologySummary", `imaging|cxr|x-ray|ct`, &out.RadiologySummary)
	capture("Cardiac Diagnostics", "echocardiogramEf", `echo|echocardiogram|tte`, &out.EchocardiogramEF)
	capture("Respiratory Diagnostics", "respiratorySupport", `oxygen|respiratory support|ventilation|bipap`, &out.RespiratorySupport)
	capture("Interdisciplinary", "nutritionAssessment", `nutrition|dietitian|malnutrition`, &out.NutritionAssessment)

	// Inline lab/biomarker fallback for tabular or unlabeled OCR text
	captureInline := func(section, field, pattern string, target *string) {
		if strings.TrimSpace(*target) != "" {
			return
		}
		re := regexp.MustCompile(`(?i)` + pattern)
		matches := re.FindAllString(text, -1)
		if len(matches) == 0 {
			return
		}
		joined := strings.Join(matches, "; ")
		*target = joined
		out.ExtractedSpans = append(out.ExtractedSpans, domain.ExtractedFieldSpan{
			Section:    section,
			Field:      field,
			Value:      joined,
			QuoteSpan:  matches[0],
			Confidence: 0.85,
		})
	}
	captureInline("Laboratory Results", "lactate", `\blactate\b[^\n;]{0,24}\d+(?:\.\d+)?(?:\s*mmol/L)?`, &out.Lactate)
	captureInline("Laboratory Results", "troponinOrBnp", `\b(?:nt-?pro)?bnp\b[^\n;]{0,24}[0-9,]+(?:\.\d+)?(?:\s*pg/mL)?|\btroponin\b[^\n;]{0,24}\d+(?:\.\d+)?`, &out.TroponinOrBNP)
	captureInline("Laboratory Results", "abgOrVbg", `\b(?:ph\s*\d\.\d{1,2}|paco2\s*\d{2,3}|pao2\s*\d{2,3})\b[^\n;]{0,30}`, &out.ABGOrVBG)
	captureInline("Laboratory Results", "labsSummary", `\b(?:creatinine|cr|bun|egfr|wbc|hgb|platelets)\b[^\n;]{0,28}\d+(?:\.\d+)?`, &out.LabsSummary)
	captureInline("Cardiac Diagnostics", "echocardiogramEf", `\b(?:lv)?ef\b[^\n;]{0,16}\d{1,2}(?:\.\d+)?\s*%`, &out.EchocardiogramEF)

	// If text had no structured section labels at all, place verbatim summary in HPI/Labs so pipeline still inspects it
	if len(out.ExtractedSpans) == 0 && strings.TrimSpace(text) != "" {
		out.HPI = strings.TrimSpace(text)
		out.ExtractedSpans = append(out.ExtractedSpans, domain.ExtractedFieldSpan{
			Section:    "History & Physical",
			Field:      "hpi",
			Value:      out.HPI,
			QuoteSpan:  out.HPI,
			Confidence: 0.70,
		})
	}
	return out
}

// RefineClarificationsAndQueries uses the configured LLM (when not offline) to polish
// deterministic Documentation Clarifications and Physician Queries against Clinical Indicators
// while preserving exact 1-to-1 item counts and AHIMA/ACDIS non-leading query phrasing.
func (a *MultiProviderAIAdapter) RefineClarificationsAndQueries(
	ctx context.Context,
	indicators domain.ClinicalIndicatorsSummary,
	clarifications, queries []string,
) ([]string, []string, error) {
	if a.mode == "offline" || a.apiKey == "" || len(clarifications) == 0 || len(queries) == 0 {
		return clarifications, queries, nil
	}
	payloadBytes, _ := json.Marshal(map[string]any{
		"clinicalIndicators": indicators,
		"clarifications":     clarifications,
		"physicianQueries":   queries,
	})
	prompt := "You are an AHIMA/ACDIS-certified Clinical Documentation Integrity (CDI) specialist. " +
		"Given the grounded Clinical Indicators (PHI-redacted) and the deterministic Documentation Clarifications and Physician Queries, " +
		"refine each clarification and query to be crisp, clinically accurate, and specific to the documented findings and biomarkers. " +
		"STRICT RULES:\n" +
		"1. Return ONLY valid JSON: {\"clarifications\": [...], \"physicianQueries\": [...]}.\n" +
		"2. Keep the EXACT same array lengths as the input (" + fmt.Sprintf("%d", len(clarifications)) + " clarifications, " + fmt.Sprintf("%d", len(queries)) + " queries) in the same 1-to-1 order.\n" +
		"3. Every physician query MUST be non-leading and follow: \"Based on your clinical judgment and the clinical findings documented above, please clarify ... for this encounter.\"\n" +
		"4. Never invent lab values, vitals, diagnoses, or dates not present in the input.\n\n" +
		"Input JSON:\n" + string(payloadBytes)

	raw, err := a.callStructuredLLM(ctx, prompt)
	if err != nil {
		return clarifications, queries, err
	}
	var parsed struct {
		Clarifications   []string `json:"clarifications"`
		PhysicianQueries []string `json:"physicianQueries"`
	}
	if err := json.Unmarshal([]byte(cleanJSONResponse(raw)), &parsed); err != nil {
		return clarifications, queries, err
	}
	if len(parsed.Clarifications) != len(clarifications) || len(parsed.PhysicianQueries) != len(queries) {
		return clarifications, queries, fmt.Errorf("llm clarification/query count mismatch")
	}
	allowedNums := extractGroundedNumberSet(string(payloadBytes))
	for i := range parsed.Clarifications {
		if strings.TrimSpace(parsed.Clarifications[i]) == "" || !numbersGroundedInSet(parsed.Clarifications[i], allowedNums) {
			parsed.Clarifications[i] = clarifications[i]
		}
	}
	for i := range parsed.PhysicianQueries {
		q := strings.TrimSpace(parsed.PhysicianQueries[i])
		if q == "" || !strings.HasPrefix(strings.ToLower(q), "based on your clinical judgment") || !numbersGroundedInSet(q, allowedNums) {
			parsed.PhysicianQueries[i] = queries[i]
		}
	}
	return parsed.Clarifications, parsed.PhysicianQueries, nil
}

var reGroundedNum = regexp.MustCompile(`\b\d+(?:\.\d+)?\b`)

func extractGroundedNumberSet(text string) map[string]bool {
	out := make(map[string]bool)
	for _, m := range reGroundedNum.FindAllString(text, -1) {
		out[m] = true
	}
	return out
}

func numbersGroundedInSet(text string, allowed map[string]bool) bool {
	for _, m := range reGroundedNum.FindAllString(text, -1) {
		if len(m) == 1 && !strings.Contains(m, ".") {
			continue // Allow single-digit stage/list numerals (e.g. stage 3)
		}
		if !allowed[m] {
			return false
		}
	}
	return true
}
