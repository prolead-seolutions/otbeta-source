import { Inject, Injectable, signal } from '@angular/core';
import { catchError, finalize, of, tap } from 'rxjs';
import { CDIAudit, createEmptyAudit } from '../../domain/audit.model';
import {
  CDIAuditReport,
  CodingValidationReport,
  PipelineRunResult,
  StructuredExtractionOutput
} from '../../domain/cdi-engine.model';
import { AUDIT_GATEWAY, AuditGateway } from '../ports/gateways';

@Injectable({ providedIn: 'root' })
export class AuditFacade {
  readonly audits = signal<CDIAudit[]>([]);
  readonly selectedAudit = signal<CDIAudit>(createEmptyAudit());
  readonly pipelineResult = signal<PipelineRunResult | null>(null);
  readonly codingValidationReport = signal<CodingValidationReport | null>(null);
  readonly extractionResult = signal<StructuredExtractionOutput | null>(null);
  readonly auditReport = signal<CDIAuditReport | null>(null);
  readonly loading = signal<boolean>(false);
  readonly errorMessage = signal<string | null>(null);
  readonly statusMessage = signal<string | null>(null);

  constructor(@Inject(AUDIT_GATEWAY) private readonly auditGateway: AuditGateway) {}

  refreshAudits(): void {
    this.auditGateway
      .listAudits()
      .pipe(catchError(() => of([])))
      .subscribe((list) => this.audits.set(list));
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
}
