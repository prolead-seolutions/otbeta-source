package usecase

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"regexp"
	"strings"

	"github.com/otbeta/cdi-platform/internal/domain"
)

var rePageRef = regexp.MustCompile(`\s*\(pp?\.\s*[0-9,\s\-–]+\)`)

// RenderAuditReportDOCX builds a styled Office Open XML (.docx) CDI Audit Report using stdlib archive/zip.
func RenderAuditReportDOCX(report *domain.CDIAuditReport) ([]byte, error) {
	if report == nil {
		return nil, &domain.DomainError{Sentinel: domain.ErrInvalidInput, Message: "report is nil"}
	}

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	contentTypes := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
  <Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
  <Default Extension="xml" ContentType="application/xml"/>
  <Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>
</Types>`

	rels := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/>
</Relationships>`

	docXML := buildDocxDocumentXML(report)

	files := []struct {
		name string
		body string
	}{
		{name: "[Content_Types].xml", body: contentTypes},
		{name: "_rels/.rels", body: rels},
		{name: "word/document.xml", body: docXML},
	}

	for _, f := range files {
		w, err := zw.Create(f.name)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write([]byte(f.body)); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func xmlEsc(s string) string {
	var esc bytes.Buffer
	_ = xml.EscapeText(&esc, []byte(s))
	return esc.String()
}

func nonEmpty(v, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return strings.TrimSpace(v)
}

func buildDocxDocumentXML(r *domain.CDIAuditReport) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	b.WriteString(`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>`)

	addPara := func(text string, bold bool, sizeHalfPts int, colorHex string, spacingAfter int) {
		b.WriteString(`<w:p><w:pPr><w:spacing w:after="` + fmt.Sprintf("%d", spacingAfter) + `"/></w:pPr><w:r><w:rPr><w:rFonts w:ascii="Calibri" w:hAnsi="Calibri"/>`)
		if bold {
			b.WriteString(`<w:b/>`)
		}
		if sizeHalfPts > 0 {
			b.WriteString(fmt.Sprintf(`<w:sz w:val="%d"/><w:szCs w:val="%d"/>`, sizeHalfPts, sizeHalfPts))
		}
		if colorHex != "" {
			b.WriteString(fmt.Sprintf(`<w:color w:val="%s"/>`, colorHex))
		}
		b.WriteString(`</w:rPr><w:t xml:space="preserve">`)
		b.WriteString(xmlEsc(text))
		b.WriteString(`</w:t></w:r></w:p>`)
	}

	addSectionHeader := func(title string) {
		b.WriteString(`<w:p><w:pPr><w:shd w:val="clear" w:color="auto" w:fill="EEF3F9"/><w:spacing w:before="220" w:after="100"/><w:pBdr><w:bottom w:val="single" w:sz="8" w:space="4" w:color="0F4C81"/></w:pBdr></w:pPr>`)
		b.WriteString(`<w:r><w:rPr><w:rFonts w:ascii="Calibri" w:hAnsi="Calibri"/><w:b/><w:sz w:val="23"/><w:szCs w:val="23"/><w:color w:val="0F4C81"/></w:rPr><w:t xml:space="preserve"> `)
		b.WriteString(xmlEsc(title))
		b.WriteString(`</w:t></w:r></w:p>`)
	}

	addTableStart := func(colWidths []int) {
		b.WriteString(`<w:tbl><w:tblPr><w:tblW w:w="9360" w:type="dxa"/><w:tblBorders>`)
		b.WriteString(`<w:top w:val="single" w:sz="4" w:space="0" w:color="D6E0EC"/>`)
		b.WriteString(`<w:left w:val="single" w:sz="4" w:space="0" w:color="D6E0EC"/>`)
		b.WriteString(`<w:bottom w:val="single" w:sz="4" w:space="0" w:color="D6E0EC"/>`)
		b.WriteString(`<w:right w:val="single" w:sz="4" w:space="0" w:color="D6E0EC"/>`)
		b.WriteString(`<w:insideH w:val="single" w:sz="4" w:space="0" w:color="D6E0EC"/>`)
		b.WriteString(`<w:insideV w:val="single" w:sz="4" w:space="0" w:color="D6E0EC"/>`)
		b.WriteString(`</w:tblBorders></w:tblPr><w:tblGrid>`)
		for _, w := range colWidths {
			b.WriteString(fmt.Sprintf(`<w:gridCol w:w="%d"/>`, w))
		}
		b.WriteString(`</w:tblGrid>`)
	}

	addTableRow := func(cells []string, colWidths []int, header bool) {
		b.WriteString(`<w:tr>`)
		for i, c := range cells {
			fill := ""
			textColor := "132238"
			if header {
				fill = `w:fill="0F4C81"`
				textColor = "FFFFFF"
			}
			b.WriteString(fmt.Sprintf(`<w:tc><w:tcPr><w:tcW w:w="%d" w:type="dxa"/>`, colWidths[i]))
			if fill != "" {
				b.WriteString(`<w:shd w:val="clear" w:color="auto" ` + fill + `/>`)
			}
			b.WriteString(`<w:tcMar><w:top w:w="80" w:type="dxa"/><w:bottom w:w="80" w:type="dxa"/><w:left w:w="120" w:type="dxa"/><w:right w:w="120" w:type="dxa"/></w:tcMar></w:tcPr>`)
			b.WriteString(`<w:p><w:pPr><w:spacing w:after="0"/></w:pPr><w:r><w:rPr><w:rFonts w:ascii="Calibri" w:hAnsi="Calibri"/>`)
			if header {
				b.WriteString(`<w:b/>`)
			}
			b.WriteString(fmt.Sprintf(`<w:sz w:val="19"/><w:szCs w:val="19"/><w:color w:val="%s"/>`, textColor))
			b.WriteString(`</w:rPr><w:t xml:space="preserve">`)
			b.WriteString(xmlEsc(c))
			b.WriteString(`</w:t></w:r></w:p></w:tc>`)
		}
		b.WriteString(`</w:tr>`)
	}

	// Title Banner
	b.WriteString(`<w:tbl><w:tblPr><w:tblW w:w="9360" w:type="dxa"/></w:tblPr><w:tblGrid><w:gridCol w:w="9360"/></w:tblGrid><w:tr><w:tc><w:tcPr><w:tcW w:w="9360" w:type="dxa"/><w:shd w:val="clear" w:color="auto" w:fill="0F4C81"/><w:tcMar><w:top w:w="160" w:type="dxa"/><w:bottom w:w="160" w:type="dxa"/><w:left w:w="200" w:type="dxa"/><w:right w:w="200" w:type="dxa"/></w:tcMar></w:tcPr>`)
	addPara("CLINICAL DOCUMENTATION INTEGRITY (CDI) AUDIT REPORT", true, 30, "FFFFFF", 40)
	addPara(fmt.Sprintf("%s  |  AHIMA/ACDIS Compliant Query Review  |  Report %s", r.GuidelineCycle, r.ReportID), false, 18, "DCE8F5", 0)
	b.WriteString(`</w:tc></w:tr></w:tbl>`)
	addPara("", false, 12, "", 60)

	// Encounter & DRG Summary Table
	sumCols := []int{2100, 2580, 2100, 2580}
	addTableStart(sumCols)
	addTableRow([]string{
		"Encounter ID", nonEmpty(r.EncounterID, r.AuditID),
		"Proposed Principal Dx", nonEmpty(r.ProposedPrincipalICD10CM, "Not assigned"),
	}, sumCols, false)
	addTableRow([]string{
		"Patient MRN", nonEmpty(r.PatientMRN, "N/A"),
		"Working / Final MS-DRG", fmt.Sprintf("%s / %s", nonEmpty(r.WorkingMSDRG, "Pending"), nonEmpty(r.FinalMSDRG, "Pending")),
	}, sumCols, false)
	addTableRow([]string{
		"Admit / Discharge", fmt.Sprintf("%s to %s", nonEmpty(r.AdmissionDate, "N/A"), nonEmpty(r.DischargeDate, "In-house")),
		"SOI / ROM", nonEmpty(r.SOIROM, "Not assigned"),
	}, sumCols, false)
	addTableRow([]string{
		"Status / Auditor", fmt.Sprintf("%s | %s", nonEmpty(r.PatientStatus, "Inpatient"), nonEmpty(r.Auditor, "CDI Specialist")),
		"Review / Generated", fmt.Sprintf("%s | %s", nonEmpty(r.ReviewDate, "N/A"), r.GeneratedAt.Format("2006-01-02 15:04 UTC")),
	}, sumCols, false)
	b.WriteString(`</w:tbl>`)

	addSectionHeader("1. EXECUTIVE CDI SUMMARY")
	addPara(stripMarkdown(r.ExecutiveSummary), false, 21, "132238", 100)

	addSectionHeader("2. CLINICAL COURSE & QUANTITATIVE BIOMARKERS")
	addPara(stripMarkdown(r.ClinicalTimelineNarrative), false, 21, "132238", 100)

	addSectionHeader("3. CDI DOCUMENTATION OPPORTUNITIES & RULE EVALUATION")
	if len(r.IdentifiedGaps) == 0 {
		addPara("No CDI documentation gaps triggered for this encounter.", false, 21, "132238", 100)
	} else {
		gapCols := []int{2200, 1500, 3660, 2000}
		addTableStart(gapCols)
		addTableRow([]string{"Clinical Rule", "Outcome", "Documentation Gap", "FY 2027 Reference"}, gapCols, true)
		for _, g := range r.IdentifiedGaps {
			addTableRow([]string{
				fmt.Sprintf("%s (%s)", g.RuleName, g.RuleID),
				humanizeOutcome(g.Outcome),
				cleanGapText(g.RuleName, g.DocumentationGap),
				cleanGuidelineRef(g.GuidelineSource),
			}, gapCols, false)
		}
		b.WriteString(`</w:tbl>`)
	}

	addSectionHeader("4. PHYSICIAN QUERY GOVERNANCE & COMPLIANCE LOG")
	if len(r.QueryGovernanceSummary) == 0 {
		addPara("No physician queries have been issued for this encounter.", false, 21, "132238", 100)
	} else {
		qCols := []int{1600, 1400, 1200, 3260, 1900}
		addTableStart(qCols)
		addTableRow([]string{"Query / Rule", "Status", "Firewall", "Clinical Issue", "Provider Response"}, qCols, true)
		for _, q := range r.QueryGovernanceSummary {
			addTableRow([]string{
				fmt.Sprintf("%s\n(%s)", q.QueryID, q.RuleID),
				humanizeStatus(string(q.Status)),
				string(q.FirewallDecision),
				cleanGapText("", q.Issue),
				nonEmpty(q.ProviderResponse, "Awaiting response"),
			}, qCols, false)
		}
		b.WriteString(`</w:tbl>`)
	}

	addSectionHeader("5. ICD-10-CM CODING, SEQUENCING & POA AUDIT (SECTION 14)")
	statusText := "VALIDATED — No FY 2027 sequencing, linkage, or POA errors detected."
	if !r.CodingValidation.Valid || len(r.CodingValidation.Issues) > 0 {
		statusText = fmt.Sprintf("REVIEW REQUIRED — %d coding/POA finding(s) identified:", len(r.CodingValidation.Issues))
	}
	addPara(statusText, true, 21, "132238", 80)

	if len(r.SecondaryICD10AndPOA) > 0 {
		poaCols := []int{1600, 5960, 1800}
		addTableStart(poaCols)
		addTableRow([]string{"ICD-10-CM", "Diagnosis Description", "POA Indicator"}, poaCols, true)
		for _, dx := range r.SecondaryICD10AndPOA {
			addTableRow([]string{dx.Code, nonEmpty(dx.Description, "-"), string(dx.POA)}, poaCols, false)
		}
		b.WriteString(`</w:tbl>`)
		addPara("", false, 12, "", 60)
	}
	for _, iss := range r.CodingValidation.Issues {
		addPara(fmt.Sprintf("• [%s] %s (%s): %s", strings.ToUpper(string(iss.Severity)), iss.Code, cleanGuidelineRef(iss.GuidelineSection), iss.Message), false, 20, "132238", 60)
	}

	addSectionHeader("6. CDI ACTION PLAN & RECOMMENDATIONS")
	for _, line := range strings.Split(cleanGuidelineRef(stripMarkdown(r.RecommendationsNarrative)), "\n") {
		if strings.TrimSpace(line) != "" {
			addPara(line, false, 21, "132238", 60)
		}
	}

	addPara("", false, 12, "", 120)
	addPara("CONFIDENTIAL — PROTECTED HEALTH INFORMATION (HIPAA). Prepared for internal Clinical Documentation Integrity & Coding Quality review in accordance with AHIMA/ACDIS Practice Standards.", false, 16, "6C7F97", 0)

	b.WriteString(`<w:sectPr><w:pgSz w:w="12240" w:h="15840"/><w:pgMar w:top="1080" w:right="1080" w:bottom="1080" w:left="1080"/></w:sectPr></w:body></w:document>`)
	return b.String()
}

// RenderAuditReportPDF builds a clean, properly wrapped multi-page PDF 1.4 CDI Audit Report.
func RenderAuditReportPDF(report *domain.CDIAuditReport) ([]byte, error) {
	if report == nil {
		return nil, &domain.DomainError{Sentinel: domain.ErrInvalidInput, Message: "report is nil"}
	}

	type pdfOp struct {
		kind   string // "section", "text", "spacer"
		text   string
		bold   bool
		muted  bool
		size   int
		indent int
		gap    int
	}

	wrapText := func(text string, maxChars int) []string {
		var out []string
		for _, rawLine := range strings.Split(text, "\n") {
			rawLine = strings.TrimSpace(rawLine)
			if rawLine == "" {
				continue
			}
			words := strings.Fields(rawLine)
			cur := ""
			for _, w := range words {
				if cur == "" {
					cur = w
				} else if len(cur)+1+len(w) <= maxChars {
					cur += " " + w
				} else {
					out = append(out, cur)
					cur = w
				}
			}
			if cur != "" {
				out = append(out, cur)
			}
		}
		return out
	}

	ops := make([]pdfOp, 0, 128)
	addPara := func(text string, bold, muted bool, size, indent, maxChars, gapAfter int) {
		for _, ln := range wrapText(text, maxChars) {
			ops = append(ops, pdfOp{kind: "text", text: ln, bold: bold, muted: muted, size: size, indent: indent})
		}
		if gapAfter > 0 {
			ops = append(ops, pdfOp{kind: "spacer", gap: gapAfter})
		}
	}
	addSection := func(title string) {
		ops = append(ops, pdfOp{kind: "section", text: title, bold: true, size: 10})
	}

	addSection("1. EXECUTIVE CDI SUMMARY")
	addPara(stripMarkdown(report.ExecutiveSummary), false, false, 10, 0, 88, 6)

	addSection("2. CLINICAL COURSE & QUANTITATIVE BIOMARKERS")
	addPara(stripMarkdown(report.ClinicalTimelineNarrative), false, false, 10, 0, 88, 6)

	addSection("3. CDI DOCUMENTATION OPPORTUNITIES & RULE EVALUATION")
	if len(report.IdentifiedGaps) == 0 {
		addPara("No CDI documentation gaps triggered for this encounter.", false, false, 10, 0, 88, 6)
	} else {
		for _, g := range report.IdentifiedGaps {
			addPara(fmt.Sprintf("%s (%s)  -  %s", g.RuleName, g.RuleID, humanizeOutcome(g.Outcome)), true, false, 10, 0, 84, 0)
			addPara(cleanGapText(g.RuleName, g.DocumentationGap), false, false, 9, 10, 88, 0)
			addPara("Guideline: "+cleanGuidelineRef(g.GuidelineSource), false, true, 8, 10, 92, 6)
		}
	}

	addSection("4. PHYSICIAN QUERY GOVERNANCE & COMPLIANCE LOG")
	if len(report.QueryGovernanceSummary) == 0 {
		addPara("No physician queries issued for this encounter.", false, false, 10, 0, 88, 6)
	} else {
		for _, q := range report.QueryGovernanceSummary {
			addPara(fmt.Sprintf("%s (%s)  |  %s  |  Firewall: %s", q.QueryID, q.RuleID, humanizeStatus(string(q.Status)), q.FirewallDecision), true, false, 10, 0, 84, 0)
			addPara(cleanGapText("", q.Issue), false, false, 9, 10, 88, 0)
			if strings.TrimSpace(q.ProviderResponse) != "" {
				addPara("Provider Response: "+q.ProviderResponse, false, false, 9, 10, 88, 0)
			}
			ops = append(ops, pdfOp{kind: "spacer", gap: 6})
		}
	}

	addSection("5. ICD-10-CM CODING, SEQUENCING & POA AUDIT (SECTION 14)")
	if report.CodingValidation.Valid && len(report.CodingValidation.Issues) == 0 {
		addPara("VALIDATED: No FY 2027 sequencing, linkage, or POA errors detected.", true, false, 10, 0, 88, 4)
	} else {
		addPara(fmt.Sprintf("REVIEW REQUIRED: %d coding/POA finding(s) identified.", len(report.CodingValidation.Issues)), true, false, 10, 0, 88, 4)
	}
	if len(report.SecondaryICD10AndPOA) > 0 {
		for _, dx := range report.SecondaryICD10AndPOA {
			addPara(fmt.Sprintf("%-8s  |  POA: %-2s  |  %s", dx.Code, dx.POA, nonEmpty(dx.Description, "-")), false, false, 9, 10, 88, 1)
		}
		ops = append(ops, pdfOp{kind: "spacer", gap: 4})
	}
	for _, iss := range report.CodingValidation.Issues {
		addPara(fmt.Sprintf("[%s] %s (%s): %s", strings.ToUpper(string(iss.Severity)), iss.Code, cleanGuidelineRef(iss.GuidelineSection), iss.Message), false, false, 9, 10, 88, 4)
	}

	addSection("6. CDI ACTION PLAN & RECOMMENDATIONS")
	addPara(cleanGuidelineRef(stripMarkdown(report.RecommendationsNarrative)), false, false, 9, 0, 90, 4)

	type pageBuf struct {
		stream string
	}
	var pages []pageBuf
	var curStream bytes.Buffer
	y := 748

	startPage := func(isFirst bool) {
		curStream.Reset()
		if isFirst {
			// Navy Header Banner (x=40, w=532)
			curStream.WriteString("0.059 0.298 0.506 rg\n40 704 532 54 re f\n")
			curStream.WriteString("BT\n1 1 1 rg\n/F2 13 Tf 1 0 0 1 52 736 Tm (CLINICAL DOCUMENTATION INTEGRITY \\(CDI\\) AUDIT REPORT) Tj\n")
			curStream.WriteString("/F1 8.5 Tf 1 0 0 1 52 718 Tm (" + escapePDFString(toASCII(fmt.Sprintf("%s  |  Report %s", report.GuidelineCycle, report.ReportID))) + ") Tj\nET\n")

			// Compute wrapped summary rows so right-column values NEVER overflow x=572
			leftPairs := [][2]string{
				{"ENCOUNTER ID", nonEmpty(report.EncounterID, report.AuditID)},
				{"PATIENT MRN", nonEmpty(report.PatientMRN, "N/A")},
				{"ADMIT / DISCHARGE", fmt.Sprintf("%s to %s", nonEmpty(report.AdmissionDate, "N/A"), nonEmpty(report.DischargeDate, "In-house"))},
				{"STATUS / AUDITOR", fmt.Sprintf("%s | %s", nonEmpty(report.PatientStatus, "Inpatient"), nonEmpty(report.Auditor, "CDI Specialist"))},
			}
			rightPairs := [][2]string{
				{"PROPOSED PRINCIPAL DX", nonEmpty(report.ProposedPrincipalICD10CM, "Not assigned")},
				{"WORKING / FINAL MS-DRG", fmt.Sprintf("%s / %s", nonEmpty(report.WorkingMSDRG, "Pending"), nonEmpty(report.FinalMSDRG, "Pending"))},
				{"SOI / ROM", nonEmpty(report.SOIROM, "Not assigned")},
				{"GENERATED", report.GeneratedAt.Format("2006-01-02 15:04 UTC")},
			}

			type renderedPair struct {
				label string
				lines []string
			}
			var leftRendered, rightRendered []renderedPair
			leftHeight, rightHeight := 0, 0
			for _, p := range leftPairs {
				lns := wrapText(p[1], 40)
				leftRendered = append(leftRendered, renderedPair{label: p[0], lines: lns})
				leftHeight += 11 + len(lns)*11 + 5
			}
			for _, p := range rightPairs {
				lns := wrapText(p[1], 44)
				rightRendered = append(rightRendered, renderedPair{label: p[0], lines: lns})
				rightHeight += 11 + len(lns)*11 + 5
			}
			boxContentH := leftHeight
			if rightHeight > boxContentH {
				boxContentH = rightHeight
			}
			boxTop := 694
			boxH := boxContentH + 14
			boxBottom := boxTop - boxH

			curStream.WriteString(fmt.Sprintf("0.957 0.969 0.984 rg\n40 %d 532 %d re f\n", boxBottom, boxH))
			curStream.WriteString(fmt.Sprintf("0.839 0.878 0.925 RG 0.8 w\n40 %d 532 %d re S\n", boxBottom, boxH))

			curStream.WriteString("BT\n")
			ly := boxTop - 16
			for _, rp := range leftRendered {
				curStream.WriteString(fmt.Sprintf("0.42 0.50 0.59 rg\n/F2 7.5 Tf 1 0 0 1 50 %d Tm (%s) Tj\n", ly, escapePDFString(toASCII(rp.label))))
				ly -= 11
				curStream.WriteString("0.075 0.133 0.220 rg\n")
				for _, ln := range rp.lines {
					curStream.WriteString(fmt.Sprintf("/F1 9 Tf 1 0 0 1 50 %d Tm (%s) Tj\n", ly, escapePDFString(toASCII(ln))))
					ly -= 11
				}
				ly -= 5
			}

			ry := boxTop - 16
			for _, rp := range rightRendered {
				curStream.WriteString(fmt.Sprintf("0.42 0.50 0.59 rg\n/F2 7.5 Tf 1 0 0 1 304 %d Tm (%s) Tj\n", ry, escapePDFString(toASCII(rp.label))))
				ry -= 11
				curStream.WriteString("0.075 0.133 0.220 rg\n")
				for _, ln := range rp.lines {
					curStream.WriteString(fmt.Sprintf("/F1 9 Tf 1 0 0 1 304 %d Tm (%s) Tj\n", ry, escapePDFString(toASCII(ln))))
					ry -= 11
				}
				ry -= 5
			}
			curStream.WriteString("ET\n")
			y = boxBottom - 16
		} else {
			curStream.WriteString("BT\n0.42 0.50 0.59 rg\n/F2 8 Tf 1 0 0 1 40 762 Tm (" + escapePDFString(toASCII(fmt.Sprintf("CDI Audit Report - %s (%s) [Continued]", nonEmpty(report.EncounterID, report.AuditID), report.ReportID))) + ") Tj\nET\n")
			curStream.WriteString("0.839 0.878 0.925 RG 0.6 w 40 755 m 572 755 l S\n")
			y = 736
		}
	}

	finishPage := func(pageNum int) {
		curStream.WriteString("0.839 0.878 0.925 RG 0.6 w 40 42 m 572 42 l S\n")
		curStream.WriteString(fmt.Sprintf("BT\n0.42 0.50 0.59 rg\n/F1 7.5 Tf 1 0 0 1 40 28 Tm (CONFIDENTIAL - PROTECTED HEALTH INFORMATION | AHIMA/ACDIS & FY 2027 ICD-10-CM Guidelines) Tj\n/F2 7.5 Tf 1 0 0 1 536 28 Tm (Page %d) Tj\nET\n", pageNum))
		pages = append(pages, pageBuf{stream: curStream.String()})
	}

	startPage(true)
	for _, op := range ops {
		if op.kind == "spacer" {
			y -= op.gap
			continue
		}
		needed := op.size + 5
		if op.kind == "section" {
			needed = 30
		}
		if y-needed < 54 {
			finishPage(len(pages) + 1)
			startPage(false)
		}

		if op.kind == "section" {
			y -= 8
			curStream.WriteString(fmt.Sprintf("0.933 0.953 0.976 rg\n40 %d 532 19 re f\n", y-5))
			curStream.WriteString(fmt.Sprintf("0.059 0.298 0.506 RG 1.0 w 40 %d m 572 %d l S\n", y-5, y-5))
			curStream.WriteString(fmt.Sprintf("BT\n0.059 0.298 0.506 rg\n/F2 10 Tf 1 0 0 1 46 %d Tm (%s) Tj\nET\n", y+1, escapePDFString(toASCII(op.text))))
			y -= 22
			continue
		}

		font := "/F1"
		if op.bold {
			font = "/F2"
		}
		color := "0.075 0.133 0.220 rg"
		if op.muted {
			color = "0.42 0.50 0.59 rg"
		}
		curStream.WriteString(fmt.Sprintf("BT\n%s\n%s %d Tf 1 0 0 1 %d %d Tm (%s) Tj\nET\n", color, font, op.size, 42+op.indent, y, escapePDFString(toASCII(op.text))))
		y -= op.size + 4
	}
	finishPage(len(pages) + 1)

	var out bytes.Buffer
	offsets := make([]int, 0, 5+len(pages)*2)
	writeObj := func(id int, body string) {
		offsets = append(offsets, out.Len())
		out.WriteString(fmt.Sprintf("%d 0 obj\n%s\nendobj\n", id, body))
	}

	out.WriteString("%PDF-1.4\n")
	writeObj(1, "<< /Type /Catalog /Pages 2 0 R >>")

	pageIDs := make([]string, 0, len(pages))
	for idx := range pages {
		pageIDs = append(pageIDs, fmt.Sprintf("%d 0 R", 5+idx*2+1))
	}
	writeObj(2, fmt.Sprintf("<< /Type /Pages /Kids [ %s ] /Count %d >>", strings.Join(pageIDs, " "), len(pages)))
	writeObj(3, "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>")
	writeObj(4, "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold >>")

	for idx, p := range pages {
		contentObjID := 5 + idx*2
		pageObjID := contentObjID + 1
		writeObj(contentObjID, fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", len(p.stream), p.stream))
		writeObj(pageObjID, fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Resources << /Font << /F1 3 0 R /F2 4 0 R >> >> /Contents %d 0 R >>", contentObjID))
	}

	xrefOffset := out.Len()
	out.WriteString(fmt.Sprintf("xref\n0 %d\n0000000000 65535 f \n", len(offsets)+1))
	for _, off := range offsets {
		out.WriteString(fmt.Sprintf("%010d 00000 n \n", off))
	}
	out.WriteString(fmt.Sprintf("trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets)+1, xrefOffset))
	return out.Bytes(), nil
}

// cleanGapText strips redundant "RuleName (gap_type): " prefixes when already printed under the RuleName heading.
func cleanGapText(ruleName, gap string) string {
	s := strings.TrimSpace(gap)
	if ruleName != "" && strings.HasPrefix(s, ruleName) {
		rest := strings.TrimPrefix(s, ruleName)
		if idx := strings.Index(rest, "):"); idx != -1 && idx < 40 {
			s = strings.TrimSpace(rest[idx+2:])
		}
	}
	return s
}

func humanizeOutcome(o domain.RuleOutcome) string {
	switch o {
	case domain.OutcomeQueryCandidate:
		return "Query Candidate"
	case domain.OutcomeManualReview:
		return "Manual CDI Review"
	case domain.OutcomeSuppressed:
		return "Suppressed (Active Query)"
	case domain.OutcomeNoQuery:
		return "Criteria Met / No Query"
	default:
		return string(o)
	}
}

func humanizeStatus(s string) string {
	switch s {
	case "pending_cdi_review":
		return "Pending CDI Review"
	case "compliance_blocked":
		return "Compliance Blocked"
	case "approved":
		return "Approved"
	case "sent_to_provider":
		return "Sent to Provider"
	case "answered":
		return "Answered"
	case "suppressed":
		return "Suppressed"
	default:
		return s
	}
}

func escapePDFString(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, "(", `\(`)
	s = strings.ReplaceAll(s, ")", `\)`)
	return s
}

func stripMarkdown(s string) string {
	s = strings.ReplaceAll(s, "**", "")
	s = strings.ReplaceAll(s, "*(", "(")
	s = strings.ReplaceAll(s, ")*", ")")
	s = strings.ReplaceAll(s, "`", "")
	return s
}

func cleanGuidelineRef(s string) string {
	return strings.TrimSpace(rePageRef.ReplaceAllString(s, ""))
}

func toASCII(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch r {
		case '—', '–':
			b.WriteByte('-')
		case '•':
			b.WriteByte('-')
		case '≥':
			b.WriteString(">=")
		case '≤':
			b.WriteString("<=")
		default:
			if r >= 32 && r <= 126 {
				b.WriteRune(r)
			} else if r > 126 {
				b.WriteByte(' ')
			}
		}
	}
	return b.String()
}
