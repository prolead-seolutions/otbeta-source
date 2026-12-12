import { CommonModule } from '@angular/common';
import { Component, inject } from '@angular/core';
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
