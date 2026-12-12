import { HttpClient, HttpParams } from '@angular/common/http';
import { Injectable } from '@angular/core';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import {
  AuditGateway,
  GuidelineGateway,
  OcrImagePayload,
  QueryGateway,
  RuleGateway
} from '../../core/application/ports/gateways';
import { CDIAudit } from '../../core/domain/audit.model';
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
} from '../../core/domain/cdi-engine.model';

@Injectable({ providedIn: 'root' })
export class HttpAuditGateway implements AuditGateway {
  private readonly baseUrl = `${environment.apiBaseUrl}/audits`;

  constructor(private readonly http: HttpClient) {}

  listAudits(): Observable<CDIAudit[]> {
    return this.http.get<CDIAudit[]>(this.baseUrl);
  }

  getAudit(id: string): Observable<CDIAudit> {
    return this.http.get<CDIAudit>(`${this.baseUrl}/${id}`);
  }

  createAudit(audit: CDIAudit): Observable<CDIAudit> {
    return this.http.post<CDIAudit>(this.baseUrl, audit);
  }

  updateAudit(id: string, audit: CDIAudit): Observable<CDIAudit> {
    return this.http.put<CDIAudit>(`${this.baseUrl}/${id}`, audit);
  }

  deleteAudit(id: string): Observable<void> {
    return this.http.delete<void>(`${this.baseUrl}/${id}`);
  }

  evaluateAudit(id: string): Observable<PipelineRunResult> {
    return this.http.post<PipelineRunResult>(`${this.baseUrl}/${id}/evaluate`, {});
  }

  validateCoding(audit: CDIAudit): Observable<CodingValidationReport> {
    return this.http.post<CodingValidationReport>(`${environment.apiBaseUrl}/coding/validate`, audit);
  }

  analyzeRawText(
    auditId: string,
    rawText: string,
    applyToAudit: boolean
  ): Observable<StructuredExtractionOutput> {
    const targetUrl =
      auditId && auditId !== 'draft'
        ? `${this.baseUrl}/${auditId}/analyze-text`
        : `${this.baseUrl}/draft/analyze-text`;
    return this.http.post<StructuredExtractionOutput>(targetUrl, {
      rawText,
      applyToAudit: Boolean(auditId && auditId !== 'draft' && applyToAudit)
    });
  }

  ocrScanImage(
    imageBase64: string,
    mimeType: string,
    auditId?: string,
    applyToAudit = true
  ): Observable<StructuredExtractionOutput> {
    return this.ocrScanImages([{ fileName: 'page-1', mimeType, imageBase64 }], auditId, applyToAudit);
  }

  ocrScanImages(
    images: OcrImagePayload[],
    auditId?: string,
    applyToAudit = true
  ): Observable<StructuredExtractionOutput> {
    const targetUrl =
      auditId && auditId !== 'draft'
        ? `${this.baseUrl}/${auditId}/ocr-scan`
        : `${environment.apiBaseUrl}/ocr/scan`;
    return this.http.post<StructuredExtractionOutput>(targetUrl, {
      images,
      applyToAudit: Boolean(auditId && auditId !== 'draft' && applyToAudit)
    });
  }

  generateAuditReport(auditId: string): Observable<CDIAuditReport> {
    return this.http.post<CDIAuditReport>(`${this.baseUrl}/${auditId}/report`, {});
  }

  exportAuditReport(auditId: string, format: 'pdf' | 'docx'): Observable<Blob> {
    return this.http.get(`${this.baseUrl}/${auditId}/report/export`, {
      params: { format },
      responseType: 'blob'
    });
  }

  importFhirBundle(bundle: unknown): Observable<CDIAudit> {
    return this.http.post<CDIAudit>(`${environment.apiBaseUrl}/fhir/import`, bundle);
  }
}

@Injectable({ providedIn: 'root' })
export class HttpQueryGateway implements QueryGateway {
  private readonly baseUrl = `${environment.apiBaseUrl}/queries`;

  constructor(private readonly http: HttpClient) {}

  listQueries(auditId?: string, status?: string): Observable<PhysicianQuery[]> {
    let params = new HttpParams();
    if (auditId) {
      params = params.set('auditId', auditId);
    }
    if (status) {
      params = params.set('status', status);
    }
    return this.http.get<PhysicianQuery[]>(this.baseUrl, { params });
  }

  createQuery(query: Partial<PhysicianQuery>): Observable<PhysicianQuery> {
    return this.http.post<PhysicianQuery>(this.baseUrl, query);
  }

  validateDraft(query: Partial<PhysicianQuery>): Observable<ComplianceCheckResult> {
    return this.http.post<ComplianceCheckResult>(`${this.baseUrl}/validate`, query);
  }

  reviewQuery(
    id: string,
    payload: { action: string; cdiReviewer: string; notes: string; updatedText: string }
  ): Observable<PhysicianQuery> {
    return this.http.post<PhysicianQuery>(`${this.baseUrl}/${id}/review`, payload);
  }

  recordProviderResponse(id: string, providerResponse: string): Observable<PhysicianQuery> {
    return this.http.post<PhysicianQuery>(`${this.baseUrl}/${id}/response`, { providerResponse });
  }

  getQueryHistory(id: string): Observable<QueryAuditEvent[]> {
    return this.http.get<QueryAuditEvent[]>(`${this.baseUrl}/${id}/history`);
  }

  refineWithAI(id: string): Observable<PhysicianQuery> {
    return this.http.post<PhysicianQuery>(`${this.baseUrl}/${id}/ai-refine`, {});
  }
}

@Injectable({ providedIn: 'root' })
export class HttpRuleGateway implements RuleGateway {
  private readonly baseUrl = `${environment.apiBaseUrl}/rules`;

  constructor(private readonly http: HttpClient) {}

  listRules(activeOnly = false): Observable<CDIRule[]> {
    const params = new HttpParams().set('activeOnly', String(activeOnly));
    return this.http.get<CDIRule[]>(this.baseUrl, { params });
  }

  saveRule(rule: CDIRule): Observable<CDIRule> {
    return this.http.post<CDIRule>(this.baseUrl, rule);
  }
}

@Injectable({ providedIn: 'root' })
export class HttpGuidelineGateway implements GuidelineGateway {
  private readonly baseUrl = `${environment.apiBaseUrl}/guidelines`;

  constructor(private readonly http: HttpClient) {}

  listGuidelines(search?: string): Observable<GuidelineReference[]> {
    let params = new HttpParams();
    if (search) {
      params = params.set('search', search);
    }
    return this.http.get<GuidelineReference[]>(this.baseUrl, { params });
  }

  listPhiLogs(): Observable<PHIAccessLog[]> {
    return this.http.get<PHIAccessLog[]>(`${environment.apiBaseUrl}/audit-logs`);
  }
}
