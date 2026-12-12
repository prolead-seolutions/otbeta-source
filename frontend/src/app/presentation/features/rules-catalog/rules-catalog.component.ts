import { CommonModule } from '@angular/common';
import { Component, OnInit, inject } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { CdiWorkbenchFacade } from '../../../core/application/facades/cdi-workbench.facade';
import { CDIRule } from '../../../core/domain/cdi-engine.model';

@Component({
  selector: 'app-rules-catalog',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './rules-catalog.component.html',
  styleUrl: './rules-catalog.component.scss'
})
export class RulesCatalogComponent implements OnInit {
  readonly facade = inject(CdiWorkbenchFacade);

  layerFilter = '';
  selectedRule: CDIRule | null = null;
  showCreateForm = false;

  newRuleId = '';
  newRuleName = '';
  newRuleLayer: CDIRule['ruleLayer'] = 'disease_specific';
  newCategory = '';
  newFamily = '';
  newGapType: CDIRule['gapType'] = 'specificity';
  newPriority: CDIRule['priority'] = 'high';
  newGuidelineSource = 'FY 2027 ICD-10-CM';
  newTriggers = '';
  newRequiredIndicators = '';
  newDocRequired = '';
  newQueryTemplate = '';
  newAllowedResponses = 'Other (please specify)\nClinically unable to determine';

  ngOnInit(): void {
    this.facade.refreshRules();
  }

  filteredRules(): CDIRule[] {
    const all = this.facade.rules();
    if (!this.layerFilter) {
      return all;
    }
    return all.filter((r) => r.ruleLayer === this.layerFilter);
  }

  inspectRule(rule: CDIRule): void {
    this.selectedRule = rule;
  }

  toggleRule(rule: CDIRule): void {
    this.facade.toggleRuleActive(rule);
  }

  toggleCreateForm(): void {
    this.showCreateForm = !this.showCreateForm;
  }

  createRule(): void {
    const ruleId = this.newRuleId.trim().toUpperCase();
    const ruleName = this.newRuleName.trim();
    if (!ruleId || !ruleName) {
      this.facade.errorMessage.set('Rule ID and Rule Name are required.');
      return;
    }
    const splitCsv = (s: string): string[] =>
      s
        .split(',')
        .map((v) => v.trim())
        .filter(Boolean);
    const allowed = this.newAllowedResponses
      .split('\n')
      .map((v) => v.trim())
      .filter(Boolean);

    const rule: CDIRule = {
      id: `rul_${ruleId.toLowerCase()}`,
      ruleId,
      ruleName,
      ruleLayer: this.newRuleLayer,
      clinicalCategory: this.newCategory.trim() || 'General CDI',
      clinicalFamily: this.newFamily.trim() || this.newCategory.trim() || ruleId,
      triggerKeywords: splitCsv(this.newTriggers),
      triggerInEvidenceOnly: false,
      requiredIndicators: splitCsv(this.newRequiredIndicators),
      supportingIndicators: [],
      contradictoryIndicators: [],
      documentationRequired: splitCsv(this.newDocRequired),
      exclusionCriteria: [],
      queryThreshold: 1,
      gapType: this.newGapType,
      queryType: 'multiple_choice',
      allowedResponses: allowed.length > 0 ? allowed : ['Other (please specify)', 'Clinically unable to determine'],
      prohibitedResponses: [],
      queryTemplate:
        this.newQueryTemplate.trim() ||
        'Clinical findings ({{EVIDENCE}}) suggest a documentation gap. Could you please clarify?',
      humanReviewRequired: true,
      priority: this.newPriority,
      ruleVersion: '2027.1.0',
      guidelineSource: this.newGuidelineSource.trim() || 'FY 2027 ICD-10-CM',
      effectiveDate: '2026-10-01',
      active: true
    };

    this.facade.saveRule(rule, () => {
      this.showCreateForm = false;
      this.newRuleId = '';
      this.newRuleName = '';
      this.newCategory = '';
      this.newFamily = '';
      this.newTriggers = '';
      this.newRequiredIndicators = '';
      this.newDocRequired = '';
      this.newQueryTemplate = '';
    });
  }

  exportRulesJson(): void {
    const payload = JSON.stringify(this.filteredRules(), null, 2);
    const blob = new Blob([payload], { type: 'application/json' });
    const url = window.URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url;
    link.download = 'cdi-rules-catalog.json';
    link.click();
    window.URL.revokeObjectURL(url);
  }

  onImportRulesFile(event: Event): void {
    const input = event.target as HTMLInputElement;
    const file = input.files?.[0];
    if (!file) {
      return;
    }
    const reader = new FileReader();
    reader.onload = () => {
      try {
        const parsed = JSON.parse(String(reader.result ?? '[]'));
        if (Array.isArray(parsed)) {
          this.facade.importRules(parsed as CDIRule[]);
        }
      } catch {
        this.facade.errorMessage.set('Invalid JSON rule catalog file.');
      }
    };
    reader.readAsText(file);
    input.value = '';
  }
}
