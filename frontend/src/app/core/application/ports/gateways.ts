import { InjectionToken } from '@angular/core';
import { Observable } from 'rxjs';
import { CDIAudit } from '../../domain/audit.model';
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

export interface OcrImagePayload {
  fileName: string;
  mimeType: string;
  imageBase64: string;
}

export interface AuditGateway {
  listAudits(): Observable<CDIAudit[]>;
  getAudit(id: string): Observable<CDIAudit>;
  createAudit(audit: CDIAudit): Observable<CDIAudit>;
  updateAudit(id: string, audit: CDIAudit): Observable<CDIAudit>;
  deleteAudit(id: string): Observable<void>;
  evaluateAudit(id: string): Observable<PipelineRunResult>;
  validateCoding(audit: CDIAudit): Observable<CodingValidationReport>;
  analyzeRawText(auditId: string, rawText: string, applyToAudit: boolean): Observable<StructuredExtractionOutput>;
  ocrScanImage(
    imageBase64: string,
    mimeType: string,
    auditId?: string,
    applyToAudit?: boolean
  ): Observable<StructuredExtractionOutput>;
  ocrScanImages(
    images: OcrImagePayload[],
    auditId?: string,
    applyToAudit?: boolean
  ): Observable<StructuredExtractionOutput>;
  generateAuditReport(auditId: string): Observable<CDIAuditReport>;
  exportAuditReport(auditId: string, format: 'pdf' | 'docx'): Observable<Blob>;
  importFhirBundle(bundle: unknown): Observable<CDIAudit>;
}

export interface QueryGateway {
  listQueries(auditId?: string, status?: string): Observable<PhysicianQuery[]>;
  createQuery(query: Partial<PhysicianQuery>): Observable<PhysicianQuery>;
  validateDraft(query: Partial<PhysicianQuery>): Observable<ComplianceCheckResult>;
  reviewQuery(
    id: string,
    payload: { action: string; cdiReviewer: string; notes: string; updatedText: string }
  ): Observable<PhysicianQuery>;
  recordProviderResponse(id: string, providerResponse: string): Observable<PhysicianQuery>;
  getQueryHistory(id: string): Observable<QueryAuditEvent[]>;
  refineWithAI(id: string): Observable<PhysicianQuery>;
}

export interface RuleGateway {
  listRules(activeOnly?: boolean): Observable<CDIRule[]>;
  saveRule(rule: CDIRule): Observable<CDIRule>;
}

export interface GuidelineGateway {
  listGuidelines(search?: string): Observable<GuidelineReference[]>;
  listPhiLogs(): Observable<PHIAccessLog[]>;
}

export const AUDIT_GATEWAY = new InjectionToken<AuditGateway>('AUDIT_GATEWAY');
export const QUERY_GATEWAY = new InjectionToken<QueryGateway>('QUERY_GATEWAY');
export const RULE_GATEWAY = new InjectionToken<RuleGateway>('RULE_GATEWAY');
export const GUIDELINE_GATEWAY = new InjectionToken<GuidelineGateway>('GUIDELINE_GATEWAY');
