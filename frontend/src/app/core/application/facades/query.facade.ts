import { Inject, Injectable, computed, signal } from '@angular/core';
import { catchError, of, tap } from 'rxjs';
import { PhysicianQuery, QueryAuditEvent } from '../../domain/cdi-engine.model';
import { QUERY_GATEWAY, QueryGateway } from '../ports/gateways';

@Injectable({ providedIn: 'root' })
export class QueryFacade {
  readonly queries = signal<PhysicianQuery[]>([]);
  readonly selectedQueryHistory = signal<QueryAuditEvent[]>([]);
  readonly pendingReviewCount = computed(
    () => this.queries().filter((q) => q.status === 'pending_cdi_review').length
  );
  readonly providerInboxCount = computed(
    () => this.queries().filter((q) => q.status === 'sent_to_provider' || q.status === 'approved').length
  );

  constructor(@Inject(QUERY_GATEWAY) private readonly queryGateway: QueryGateway) {}

  refreshQueries(auditId?: string, status?: string): void {
    this.queryGateway
      .listQueries(auditId, status)
      .pipe(
        tap((list) => this.queries.set(list)),
        catchError(() => of([]))
      )
      .subscribe();
  }
}
