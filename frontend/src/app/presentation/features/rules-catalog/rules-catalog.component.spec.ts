import { ComponentFixture, TestBed } from '@angular/core/testing';
import { of } from 'rxjs';
import {
  AUDIT_GATEWAY,
  GUIDELINE_GATEWAY,
  QUERY_GATEWAY,
  RULE_GATEWAY
} from '../../../core/application/ports/gateways';
import { CDIRule } from '../../../core/domain/cdi-engine.model';
import { RulesCatalogComponent } from './rules-catalog.component';

describe('RulesCatalogComponent', () => {
  let fixture: ComponentFixture<RulesCatalogComponent>;
  let component: RulesCatalogComponent;

  const mockRules: CDIRule[] = [
    {
      id: 'rul_1',
      ruleId: 'HF_SPECIFICITY_001',
      ruleName: 'Heart Failure Specificity',
      ruleLayer: 'disease_specific',
      clinicalCategory: 'Heart Failure',
      triggerKeywords: ['heart failure'],
      triggerInEvidenceOnly: false,
      requiredIndicators: ['BNP'],
      supportingIndicators: [],
      contradictoryIndicators: [],
      documentationRequired: ['acute systolic'],
      exclusionCriteria: [],
      queryThreshold: 1,
      gapType: 'specificity',
      queryType: 'multiple_choice',
      allowedResponses: [],
      prohibitedResponses: [],
      queryTemplate: '',
      humanReviewRequired: true,
      priority: 'high',
      ruleVersion: '2027.1.0',
      guidelineSource: 'FY 2027 Sec. I.C.9.a',
      effectiveDate: '2026-10-01',
      active: true
    }
  ];

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [RulesCatalogComponent],
      providers: [
        { provide: AUDIT_GATEWAY, useValue: { listAudits: () => of([]) } },
        { provide: QUERY_GATEWAY, useValue: { listQueries: () => of([]), getQueryHistory: () => of([]) } },
        {
          provide: RULE_GATEWAY,
          useValue: { listRules: () => of(mockRules), saveRule: (r: CDIRule) => of(r) }
        },
        { provide: GUIDELINE_GATEWAY, useValue: { listGuidelines: () => of([]), listPhiLogs: () => of([]) } }
      ]
    }).compileComponents();

    fixture = TestBed.createComponent(RulesCatalogComponent);
    component = fixture.componentInstance;
    fixture.detectChanges();
  });

  it('filters rules by layer and opens spec inspector', () => {
    component.layerFilter = 'universal';
    expect(component.filteredRules().length).toBe(0);
    component.layerFilter = 'disease_specific';
    expect(component.filteredRules().length).toBe(1);
    component.inspectRule(mockRules[0]);
    expect(component.selectedRule?.ruleId).toBe('HF_SPECIFICITY_001');
  });
});
