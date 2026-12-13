import { Inject, Injectable, computed, signal } from '@angular/core';
import { catchError, finalize, forkJoin, of, tap } from 'rxjs';
import { CDIAudit, createEmptyAudit } from '../../domain/audit.model';
import {
  CDIAuditReport,
  CDIRule,
  CodingValidationReport,
  ComplianceCheckResult,
  GuidelineReference,
  PHIAccessLog,
  PhysicianQuery,
  PipelineRunResult,
  QueryAuditEvent,
  StructuredExtractionOutput
} from '../../domain/cdi-engine.model';
import {
  AUDIT_GATEWAY,
  AuditGateway,
  GUIDELINE_GATEWAY,
  GuidelineGateway,
  OcrImagePayload,
  QUERY_GATEWAY,
  QueryGateway,
  RULE_GATEWAY,
  RuleGateway
} from '../ports/gateways';

@Injectable({ providedIn: 'root' })
export class CdiWorkbenchFacade {
  readonly audits = signal<CDIAudit[]>([]);
  readonly selectedAudit = signal<CDIAudit>(createEmptyAudit());
  readonly pipelineResult = signal<PipelineRunResult | null>(null);
  readonly queries = signal<PhysicianQuery[]>([]);
  readonly rules = signal<CDIRule[]>([]);
  readonly guidelines = signal<GuidelineReference[]>([]);
  readonly liveComplianceCheck = signal<ComplianceCheckResult | null>(null);
  readonly codingValidationReport = signal<CodingValidationReport | null>(null);
  readonly selectedQueryHistory = signal<QueryAuditEvent[]>([]);
  readonly phiAccessLogs = signal<PHIAccessLog[]>([]);
  readonly extractionResult = signal<StructuredExtractionOutput | null>(null);
  readonly auditReport = signal<CDIAuditReport | null>(null);
  readonly loading = signal<boolean>(false);
  readonly errorMessage = signal<string | null>(null);
  readonly statusMessage = signal<string | null>(null);

  readonly pendingReviewCount = computed(
    () => this.queries().filter((q) => q.status === 'pending_cdi_review').length
  );
  readonly blockedCount = computed(
    () => this.queries().filter((q) => q.status === 'compliance_blocked').length
  );
  readonly approvedOrSentCount = computed(
    () =>
      this.queries().filter(
        (q) => q.status === 'approved' || q.status === 'sent_to_provider' || q.status === 'answered'
      ).length
  );

  constructor(
    @Inject(AUDIT_GATEWAY) private readonly auditGateway: AuditGateway,
    @Inject(QUERY_GATEWAY) private readonly queryGateway: QueryGateway,
    @Inject(RULE_GATEWAY) private readonly ruleGateway: RuleGateway,
    @Inject(GUIDELINE_GATEWAY) private readonly guidelineGateway: GuidelineGateway
  ) {}

  loadInitialWorkspace(): void {
    this.loading.set(true);
    this.errorMessage.set(null);
    this.auditGateway
      .listAudits()
      .pipe(
        tap((items) => {
          this.audits.set(items);
          if (items.length === 0) {
            this.selectedAudit.set(createEmptyAudit());
          } else if (!this.selectedAudit().id || !items.some((a) => a.id === this.selectedAudit().id)) {
            this.selectedAudit.set(structuredClone(items[0]));
          }
        }),
        catchError((err) => {
          this.errorMessage.set(err?.error?.error ?? 'Failed to load audits from CDI backend');
          return of([]);
        }),
        finalize(() => this.loading.set(false))
      )
      .subscribe();

    this.refreshQueries();
    this.refreshRules();
    this.refreshGuidelines();
  }

  selectAudit(audit: CDIAudit): void {
    this.selectedAudit.set(structuredClone(audit));
    this.pipelineResult.set(null);
    this.statusMessage.set(null);
  }

  startNewAudit(): void {
    this.selectedAudit.set(createEmptyAudit());
    this.pipelineResult.set(null);
    this.auditReport.set(null);
    this.codingValidationReport.set(null);
    this.extractionResult.set(null);
    this.statusMessage.set('New CDI audit form initialized.');
  }

  resetWorkspace(): void {
    this.audits.set([]);
    this.selectedAudit.set(createEmptyAudit());
    this.pipelineResult.set(null);
    this.queries.set([]);
    this.liveComplianceCheck.set(null);
    this.codingValidationReport.set(null);
    this.selectedQueryHistory.set([]);
    this.phiAccessLogs.set([]);
    this.extractionResult.set(null);
    this.auditReport.set(null);
    this.errorMessage.set(null);
    this.statusMessage.set(null);
  }

  saveAudit(audit: CDIAudit, runEvaluationAfter = false): void {
    this.loading.set(true);
    this.errorMessage.set(null);
    const req$ = audit.id
      ? this.auditGateway.updateAudit(audit.id, audit)
      : this.auditGateway.createAudit(audit);

    req$
      .pipe(
        tap((saved) => {
          this.selectedAudit.set(structuredClone(saved));
          this.statusMessage.set(`Saved audit ${saved.demographics.encounterId || saved.id}`);
          this.auditGateway.listAudits().subscribe((list) => this.audits.set(list));
          if (runEvaluationAfter && saved.id) {
            this.evaluateSelectedAudit(saved.id);
          }
        }),
        catchError((err) => {
          this.errorMessage.set(err?.error?.error ?? 'Unable to save audit');
          return of(null);
        }),
        finalize(() => this.loading.set(false))
      )
      .subscribe();
  }

  evaluateSelectedAudit(auditId: string): void {
    this.loading.set(true);
    this.errorMessage.set(null);
    this.auditGateway
      .evaluateAudit(auditId)
      .pipe(
        tap((result) => {
          this.pipelineResult.set(result);
          this.statusMessage.set(
            `Pipeline evaluated ${result.evaluations.length} triggered rule(s): ` +
              `${result.queryCandidatesCount} candidate(s), ${result.manualReviewCount} manual review, ` +
              `${result.complianceBlockedCount} firewall-blocked.`
          );
          this.refreshQueries();
          this.generateAuditReport(auditId);
        }),
        catchError((err) => {
          this.errorMessage.set(err?.error?.error ?? 'Failed to run CDI rules pipeline');
          return of(null);
        }),
        finalize(() => this.loading.set(false))
      )
      .subscribe();
  }

  refreshQueries(auditId?: string, status?: string): void {
    this.queryGateway
      .listQueries(auditId, status)
      .pipe(catchError(() => of([])))
      .subscribe((list) => this.queries.set(list));
  }

  validateQueryDraft(query: Partial<PhysicianQuery>): void {
    this.queryGateway
      .validateDraft(query)
      .pipe(catchError(() => of(null)))
      .subscribe((res) => this.liveComplianceCheck.set(res));
  }

  reviewQuery(id: string, action: string, cdiReviewer: string, notes: string, updatedText: string): void {
    this.errorMessage.set(null);
    this.queryGateway
      .reviewQuery(id, { action, cdiReviewer, notes, updatedText })
      .pipe(
        tap(() => {
          this.statusMessage.set(`Query ${id} updated (${action}).`);
          this.refreshQueries();
          this.loadQueryHistory(id);
        }),
        catchError((err) => {
          this.errorMessage.set(err?.error?.error ?? 'Compliance firewall rejected approval');
          this.refreshQueries();
          this.loadQueryHistory(id);
          return of(null);
        })
      )
      .subscribe();
  }

  recordProviderResponse(id: string, providerResponse: string): void {
    this.queryGateway
      .recordProviderResponse(id, providerResponse)
      .pipe(
        tap(() => {
          this.statusMessage.set('Provider response recorded.');
          this.refreshQueries();
          this.loadQueryHistory(id);
        }),
        catchError((err) => {
          this.errorMessage.set(err?.error?.error ?? 'Failed to record provider response');
          return of(null);
        })
      )
      .subscribe();
  }

  refreshRules(): void {
    this.ruleGateway
      .listRules(false)
      .pipe(catchError(() => of([])))
      .subscribe((list) => this.rules.set(list));
  }

  toggleRuleActive(rule: CDIRule): void {
    const updated: CDIRule = { ...rule, active: !rule.active };
    this.ruleGateway.saveRule(updated).subscribe(() => this.refreshRules());
  }

  saveRule(rule: CDIRule, onSaved?: () => void): void {
    this.loading.set(true);
    this.errorMessage.set(null);
    this.ruleGateway
      .saveRule(rule)
      .pipe(
        tap((saved) => {
          this.refreshRules();
          this.statusMessage.set(`Saved CDI rule ${saved.ruleId}.`);
          onSaved?.();
        }),
        catchError((err) => {
          this.errorMessage.set(err?.error?.error ?? 'Failed to save CDI rule');
          return of(null);
        }),
        finalize(() => this.loading.set(false))
      )
      .subscribe();
  }

  importRules(rules: CDIRule[]): void {
    if (!rules || rules.length === 0) {
      return;
    }
    this.loading.set(true);
    this.errorMessage.set(null);
    forkJoin(
      rules.map((rule) =>
        this.ruleGateway.saveRule(rule).pipe(
          catchError((err) => {
            this.errorMessage.set(err?.error?.error ?? `Failed to import rule ${rule.ruleId}`);
            return of(null);
          })
        )
      )
    )
      .pipe(
        tap((saved) => {
          const okCount = saved.filter(Boolean).length;
          this.refreshRules();
          this.statusMessage.set(`Imported ${okCount} of ${rules.length} rule(s) into catalog.`);
        }),
        finalize(() => this.loading.set(false))
      )
      .subscribe();
  }

  refreshGuidelines(search?: string): void {
    this.guidelineGateway
      .listGuidelines(search)
      .pipe(catchError(() => of([])))
      .subscribe((list) => this.guidelines.set(list));
  }

  validateCurrentCoding(audit: CDIAudit): void {
    this.errorMessage.set(null);
    this.auditGateway
      .validateCoding(audit)
      .pipe(
        tap((report) => this.codingValidationReport.set(report)),
        catchError((err) => {
          this.errorMessage.set(err?.error?.error ?? 'Failed to validate ICD-10-CM coding');
          return of(null);
        })
      )
      .subscribe();
  }

  loadQueryHistory(queryId: string): void {
    this.queryGateway
      .getQueryHistory(queryId)
      .pipe(catchError(() => of([])))
      .subscribe((events) => this.selectedQueryHistory.set(events));
  }

  loadPhiAccessLogs(): void {
    this.guidelineGateway
      .listPhiLogs()
      .pipe(catchError(() => of([])))
      .subscribe((logs) => this.phiAccessLogs.set(logs));
  }

  analyzeRawClinicalNote(auditId: string, rawText: string, applyToAudit = true, onDone?: (res: StructuredExtractionOutput) => void): void {
    if (!rawText.trim()) {
      return;
    }
    const targetAuditId = auditId || 'draft';
    this.loading.set(true);
    this.errorMessage.set(null);
    this.auditGateway
      .analyzeRawText(targetAuditId, rawText, applyToAudit)
      .pipe(
        tap((res) => {
          this.extractionResult.set(res);
          if (res.updatedAudit) {
            this.selectedAudit.set(structuredClone(res.updatedAudit));
          }
          this.statusMessage.set(
            `Extracted ${res.extractedSpans.length} field(s) via ${res.providerMode} ` +
              `(${res.redactedEntityCount} PHI token(s) redacted).`
          );
          onDone?.(res);
        }),
        catchError((err) => {
          this.errorMessage.set(err?.error?.error ?? 'Failed to analyze clinical note');
          return of(null);
        }),
        finalize(() => this.loading.set(false))
      )
      .subscribe();
  }

  ocrScanClinicalImage(
    auditId: string,
    imageBase64: string,
    mimeType: string,
    applyToAudit = true,
    onDone?: (res: StructuredExtractionOutput) => void
  ): void {
    this.ocrScanClinicalImages(
      auditId,
      [{ fileName: 'page-1', mimeType, imageBase64 }],
      applyToAudit,
      onDone
    );
  }

  ocrScanClinicalImages(
    auditId: string,
    images: OcrImagePayload[],
    applyToAudit = true,
    onDone?: (res: StructuredExtractionOutput) => void
  ): void {
    if (!images || images.length === 0) {
      return;
    }
    this.loading.set(true);
    this.errorMessage.set(null);
    this.auditGateway
      .ocrScanImages(images, auditId || undefined, applyToAudit)
      .pipe(
        tap((res) => {
          this.extractionResult.set(res);
          if (res.updatedAudit) {
            this.selectedAudit.set(structuredClone(res.updatedAudit));
          }
          this.statusMessage.set(
            `OCR scanned ${images.length} image(s) and extracted ${res.extractedSpans.length} field(s) ` +
              `(${res.redactedEntityCount} PHI token(s) redacted).`
          );
          onDone?.(res);
        }),
        catchError((err) => {
          this.errorMessage.set(err?.error?.error ?? 'Failed to run OCR scan on image(s)');
          return of(null);
        }),
        finalize(() => this.loading.set(false))
      )
      .subscribe();
  }

  generateAuditReport(auditId: string): void {
    if (!auditId) {
      return;
    }
    this.loading.set(true);
    this.errorMessage.set(null);
    this.auditGateway
      .generateAuditReport(auditId)
      .pipe(
        tap((report) => {
          this.auditReport.set(report);
          this.statusMessage.set(`Generated grounded CDI Audit Report ${report.reportId}.`);
        }),
        catchError((err) => {
          this.errorMessage.set(err?.error?.error ?? 'Failed to generate CDI audit report');
          return of(null);
        }),
        finalize(() => this.loading.set(false))
      )
      .subscribe();
  }

  downloadAuditReport(auditId: string, encounterId: string, format: 'pdf' | 'docx'): void {
    if (!auditId) {
      this.errorMessage.set('Please save the encounter audit before exporting a report.');
      return;
    }
    this.loading.set(true);
    this.errorMessage.set(null);
    this.auditGateway
      .exportAuditReport(auditId, format)
      .pipe(
        tap((blob) => {
          const safeId = (encounterId || auditId).replace(/[^a-zA-Z0-9_-]/g, '_');
          const fileName = `cdi-report-${safeId}.${format}`;
          const url = window.URL.createObjectURL(blob);
          const link = document.createElement('a');
          link.href = url;
          link.download = fileName;
          link.click();
          window.URL.revokeObjectURL(url);
          this.statusMessage.set(`Downloaded ${fileName}.`);
        }),
        catchError((err) => {
          this.errorMessage.set(err?.error?.error ?? `Failed to export ${format.toUpperCase()} report`);
          return of(null);
        }),
        finalize(() => this.loading.set(false))
      )
      .subscribe();
  }

  importFhirBundle(bundle: unknown): void {
    this.loading.set(true);
    this.errorMessage.set(null);
    this.auditGateway
      .importFhirBundle(bundle)
      .pipe(
        tap((created) => {
          this.selectedAudit.set(structuredClone(created));
          this.audits.update((list) => [created, ...list]);
          this.statusMessage.set(`Imported FHIR R4 encounter ${created.demographics.encounterId || created.id}.`);
        }),
        catchError((err) => {
          this.errorMessage.set(err?.error?.error ?? 'Failed to import FHIR R4 bundle');
          return of(null);
        }),
        finalize(() => this.loading.set(false))
      )
      .subscribe();
  }

  refineQueryWithAI(queryId: string, onRefined?: (updated: PhysicianQuery) => void): void {
    this.errorMessage.set(null);
    this.queryGateway
      .refineWithAI(queryId)
      .pipe(
        tap((updated) => {
          this.statusMessage.set('AI wording refinement passed Compliance Firewall checks.');
          this.refreshQueries();
          this.loadQueryHistory(queryId);
          onRefined?.(updated);
        }),
        catchError((err) => {
          this.errorMessage.set(err?.error?.error ?? 'Compliance Firewall blocked AI-generated refinement');
          this.loadQueryHistory(queryId);
          return of(null);
        })
      )
      .subscribe();
  }
}
