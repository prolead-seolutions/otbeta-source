import { CommonModule } from '@angular/common';
import { Component, computed, inject } from '@angular/core';
import { Router } from '@angular/router';
import { CdiWorkbenchFacade } from '../../../core/application/facades/cdi-workbench.facade';
import { CDIAudit } from '../../../core/domain/audit.model';

@Component({
  selector: 'app-dashboard',
  standalone: true,
  imports: [CommonModule],
  templateUrl: './dashboard.component.html',
  styleUrl: './dashboard.component.scss'
})
export class DashboardComponent {
  readonly facade = inject(CdiWorkbenchFacade);
  private readonly router = inject(Router);

  readonly pipelineStages = [
    '1. Clinical Data Extraction',
    '2. Provider Documentation Extraction',
    '3. Clinical Timeline Assembly',
    '4. Diagnosis / Documentation Comparison',
    '5. CDI Rule Evaluation (Universal & Disease-Specific)',
    '6. Documentation Gap Detection',
    '7. Clinical-Support Threshold Validation',
    '8. Exclusion & Duplicate Suppression',
    '9. Query Eligibility vs. Manual Review',
    '10. Nonleading Query Draft + Evidence Provenance',
    '11. Compliance Firewall -> Human CDI Review'
  ];

  readonly responseRatePct = computed(() => {
    const issued = this.facade
      .queries()
      .filter((q) => q.status === 'sent_to_provider' || q.status === 'answered');
    if (issued.length === 0) {
      return 0;
    }
    const answered = issued.filter((q) => q.status === 'answered').length;
    return Math.round((answered / issued.length) * 100);
  });

  readonly avgTurnaroundHours = computed(() => {
    const answered = this.facade
      .queries()
      .filter((q) => q.status === 'answered' && q.providerResponseAt && q.createdAt);
    if (answered.length === 0) {
      return '—';
    }
    const totalHours = answered.reduce((sum, q) => {
      const ms = new Date(q.providerResponseAt!).getTime() - new Date(q.createdAt!).getTime();
      return sum + Math.max(0, ms / 3600000);
    }, 0);
    return `${(totalHours / answered.length).toFixed(1)} hrs`;
  });

  openAudit(audit: CDIAudit): void {
    this.facade.selectAudit(audit);
    this.router.navigate(['/audits']);
  }

  createAudit(): void {
    this.facade.startNewAudit();
    this.router.navigate(['/audits']);
  }

  runAuditPipeline(audit: CDIAudit): void {
    this.facade.selectAudit(audit);
    this.facade.evaluateSelectedAudit(audit.id);
    this.router.navigate(['/audits']);
  }
}
