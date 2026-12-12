import { ComponentFixture, TestBed } from '@angular/core/testing';
import { of } from 'rxjs';
import {
  AUDIT_GATEWAY,
  GUIDELINE_GATEWAY,
  QUERY_GATEWAY,
  RULE_GATEWAY
} from '../../../core/application/ports/gateways';
import { PhysicianQuery } from '../../../core/domain/cdi-engine.model';
import { QueryComplianceComponent } from './query-compliance.component';

describe('QueryComplianceComponent', () => {
  let fixture: ComponentFixture<QueryComplianceComponent>;
  let component: QueryComplianceComponent;

  const sampleQuery: PhysicianQuery = {
    id: 'qry_1',
    auditId: 'aud_1',
    ruleId: 'HF_SPECIFICITY_001',
    ruleVersion: '2027.1.0',
    guidelineSource: 'FY 2027 Sec. I.C.9.a',
    documentationIssue: 'Missing acuity and type',
    clinicalEvidenceAndSource: '[Echo] LVEF 32%',
    nonleadingQueryText: 'Could you please clarify acuity and type of heart failure?',
    queryType: 'multiple_choice',
    options: [
      { label: 'Acute systolic heart failure', isEscapeOption: false },
      { label: 'Other (please specify)', isEscapeOption: true },
      { label: 'Clinically unable to determine', isEscapeOption: true }
    ],
    status: 'pending_cdi_review',
    complianceResult: {
      passed: true,
      firewallDecision: 'PASS',
      violations: [],
      checkedAt: new Date().toISOString()
    }
  };

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [QueryComplianceComponent],
      providers: [
        { provide: AUDIT_GATEWAY, useValue: { listAudits: () => of([]) } },
        {
          provide: QUERY_GATEWAY,
          useValue: {
            listQueries: () => of([sampleQuery]),
            validateDraft: () => of(sampleQuery.complianceResult),
            reviewQuery: () => of(sampleQuery),
            recordProviderResponse: () => of(sampleQuery),
            getQueryHistory: () => of([])
          }
        },
        { provide: RULE_GATEWAY, useValue: { listRules: () => of([]), saveRule: () => of(null) } },
        { provide: GUIDELINE_GATEWAY, useValue: { listGuidelines: () => of([]), listPhiLogs: () => of([]) } }
      ]
    }).compileComponents();

    fixture = TestBed.createComponent(QueryComplianceComponent);
    component = fixture.componentInstance;
    fixture.detectChanges();
  });

  it('loads selected query into inspector', () => {
    component.selectQuery(sampleQuery);
    expect(component.selectedQuery?.id).toBe('qry_1');
    expect(component.editedText).toContain('clarify acuity');
  });
});
