import { CommonModule } from '@angular/common';
import { Component, OnInit, inject } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { CdiWorkbenchFacade } from '../../../core/application/facades/cdi-workbench.facade';
import { PhysicianQuery } from '../../../core/domain/cdi-engine.model';

@Component({
  selector: 'app-query-compliance',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './query-compliance.component.html',
  styleUrl: './query-compliance.component.scss'
})
export class QueryComplianceComponent implements OnInit {
  readonly facade = inject(CdiWorkbenchFacade);

  statusFilter = '';
  selectedQuery: PhysicianQuery | null = null;
  editedText = '';
  reviewerName = 'Senior CDI Specialist';
  reviewNotes = '';
  providerResponseDraft = '';

  ngOnInit(): void {
    this.facade.refreshQueries();
  }

  applyFilter(): void {
    this.facade.refreshQueries(undefined, this.statusFilter || undefined);
  }

  selectQuery(q: PhysicianQuery): void {
    this.selectedQuery = structuredClone(q);
    this.editedText = q.nonleadingQueryText;
    this.reviewNotes = q.cdiReviewNotes ?? '';
    this.providerResponseDraft = q.providerResponse ?? '';
    this.facade.liveComplianceCheck.set(q.complianceResult);
    this.facade.loadQueryHistory(q.id);
  }

  runFirewallCheck(): void {
    if (!this.selectedQuery) {
      return;
    }
    this.facade.validateQueryDraft({
      ...this.selectedQuery,
      nonleadingQueryText: this.editedText
    });
  }

  submitReview(action: 'approve' | 'send' | 'suppress'): void {
    if (!this.selectedQuery) {
      return;
    }
    this.facade.reviewQuery(
      this.selectedQuery.id,
      action,
      this.reviewerName,
      this.reviewNotes,
      this.editedText
    );
  }

  submitProviderResponse(): void {
    if (!this.selectedQuery || !this.providerResponseDraft.trim()) {
      return;
    }
    this.facade.recordProviderResponse(this.selectedQuery.id, this.providerResponseDraft);
  }

  statusBadgeClass(status: string): string {
    switch (status) {
      case 'compliance_blocked':
        return 'badge badge-danger';
      case 'pending_cdi_review':
        return 'badge badge-warn';
      case 'approved':
      case 'sent_to_provider':
      case 'answered':
        return 'badge badge-success';
      default:
        return 'badge badge-info';
    }
  }
}
