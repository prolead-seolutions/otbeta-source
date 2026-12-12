import { TestBed } from '@angular/core/testing';
import { of } from 'rxjs';
import { CdiWorkbenchFacade } from './cdi-workbench.facade';
import {
  AUDIT_GATEWAY,
  AuditGateway,
  GUIDELINE_GATEWAY,
  GuidelineGateway,
  QUERY_GATEWAY,
  QueryGateway,
  RULE_GATEWAY,
  RuleGateway
} from '../ports/gateways';
import { createEmptyAudit } from '../../domain/audit.model';

describe('CdiWorkbenchFacade', () => {
  let facade: CdiWorkbenchFacade;
  let auditGatewaySpy: jasmine.SpyObj<AuditGateway>;
  let queryGatewaySpy: jasmine.SpyObj<QueryGateway>;
  let ruleGatewaySpy: jasmine.SpyObj<RuleGateway>;
  let guidelineGatewaySpy: jasmine.SpyObj<GuidelineGateway>;

  beforeEach(() => {
    const sampleAudit = { ...createEmptyAudit(), id: 'aud_test_1' };
    auditGatewaySpy = jasmine.createSpyObj<AuditGateway>('AuditGateway', [
      'listAudits',
      'getAudit',
      'createAudit',
      'updateAudit',
      'deleteAudit',
      'evaluateAudit',
      'validateCoding'
    ]);
    auditGatewaySpy.validateCoding.and.returnValue(
      of({
        auditId: 'aud_test_1',
        valid: true,
        issues: [],
        suggestedLinkages: [],
        checkedAt: new Date().toISOString()
      })
    );
    auditGatewaySpy.listAudits.and.returnValue(of([sampleAudit]));
    auditGatewaySpy.evaluateAudit.and.returnValue(
      of({
        auditId: 'aud_test_1',
        clinicalDataExtractedCount: 3,
        providerDocsExtractedCount: 2,
        timeline: [],
        diagnosisComparisonNotes: [],
        evaluations: [],
        queryCandidatesCount: 1,
        manualReviewCount: 0,
        complianceBlockedCount: 0,
        generatedQueries: [],
        executedAt: new Date().toISOString()
      })
    );

    queryGatewaySpy = jasmine.createSpyObj<QueryGateway>('QueryGateway', [
      'listQueries',
      'createQuery',
      'validateDraft',
      'reviewQuery',
      'recordProviderResponse',
      'getQueryHistory'
    ]);
    queryGatewaySpy.listQueries.and.returnValue(of([]));
    queryGatewaySpy.getQueryHistory.and.returnValue(of([]));

    ruleGatewaySpy = jasmine.createSpyObj<RuleGateway>('RuleGateway', ['listRules', 'saveRule']);
    ruleGatewaySpy.listRules.and.returnValue(of([]));

    guidelineGatewaySpy = jasmine.createSpyObj<GuidelineGateway>('GuidelineGateway', [
      'listGuidelines',
      'listPhiLogs'
    ]);
    guidelineGatewaySpy.listGuidelines.and.returnValue(of([]));
    guidelineGatewaySpy.listPhiLogs.and.returnValue(of([]));

    TestBed.configureTestingModule({
      providers: [
        CdiWorkbenchFacade,
        { provide: AUDIT_GATEWAY, useValue: auditGatewaySpy },
        { provide: QUERY_GATEWAY, useValue: queryGatewaySpy },
        { provide: RULE_GATEWAY, useValue: ruleGatewaySpy },
        { provide: GUIDELINE_GATEWAY, useValue: guidelineGatewaySpy }
      ]
    });

    facade = TestBed.inject(CdiWorkbenchFacade);
  });

  it('loads workspace and selects first encounter audit', () => {
    facade.loadInitialWorkspace();
    expect(facade.audits().length).toBe(1);
    expect(facade.selectedAudit().id).toBe('aud_test_1');
  });

  it('executes CDI pipeline and updates pipelineResult signal', () => {
    facade.evaluateSelectedAudit('aud_test_1');
    expect(facade.pipelineResult()?.queryCandidatesCount).toBe(1);
    expect(queryGatewaySpy.listQueries).toHaveBeenCalled();
  });
});
