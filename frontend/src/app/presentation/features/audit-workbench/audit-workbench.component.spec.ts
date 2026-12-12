import { ComponentFixture, TestBed } from '@angular/core/testing';
import { of } from 'rxjs';
import { AuditWorkbenchComponent } from './audit-workbench.component';
import {
  AUDIT_GATEWAY,
  GUIDELINE_GATEWAY,
  QUERY_GATEWAY,
  RULE_GATEWAY
} from '../../../core/application/ports/gateways';
import { createEmptyAudit } from '../../../core/domain/audit.model';

describe('AuditWorkbenchComponent', () => {
  let fixture: ComponentFixture<AuditWorkbenchComponent>;
  let component: AuditWorkbenchComponent;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [AuditWorkbenchComponent],
      providers: [
        {
          provide: AUDIT_GATEWAY,
          useValue: {
            listAudits: () => of([{ ...createEmptyAudit(), id: 'aud_1' }]),
            getAudit: () => of(createEmptyAudit()),
            createAudit: (a: unknown) => of(a),
            updateAudit: (_id: string, a: unknown) => of(a),
            deleteAudit: () => of(void 0),
            evaluateAudit: () => of(null),
            validateCoding: () => of(null),
            analyzeRawText: () =>
              of({
                providerMode: 'offline',
                phiRedacted: true,
                redactedEntityCount: 0,
                chiefComplaint: 'Shortness of breath',
                extractedSpans: []
              }),
            ocrScanImage: () =>
              of({
                providerMode: 'offline',
                phiRedacted: true,
                redactedEntityCount: 1,
                rawOcrText: 'Chief Complaint: Dyspnea',
                chiefComplaint: 'Dyspnea',
                extractedSpans: []
              }),
            ocrScanImages: () =>
              of({
                providerMode: 'offline',
                phiRedacted: true,
                redactedEntityCount: 1,
                rawOcrText: 'Chief Complaint: Dyspnea',
                chiefComplaint: 'Dyspnea',
                extractedSpans: []
              }),
            generateAuditReport: () => of(null),
            exportAuditReport: () => of(new Blob(['%PDF-1.4'], { type: 'application/pdf' })),
            importFhirBundle: (b: unknown) => of(b)
          }
        },
        {
          provide: QUERY_GATEWAY,
          useValue: {
            listQueries: () => of([]),
            createQuery: (q: unknown) => of(q),
            validateDraft: () => of(null),
            reviewQuery: () => of(null),
            recordProviderResponse: () => of(null),
            getQueryHistory: () => of([])
          }
        },
        {
          provide: RULE_GATEWAY,
          useValue: {
            listRules: () => of([]),
            saveRule: (r: unknown) => of(r)
          }
        },
        {
          provide: GUIDELINE_GATEWAY,
          useValue: {
            listGuidelines: () => of([]),
            listPhiLogs: () => of([])
          }
        }
      ]
    }).compileComponents();

    fixture = TestBed.createComponent(AuditWorkbenchComponent);
    component = fixture.componentInstance;
    fixture.detectChanges();
  });

  it('creates the 14-section CDI audit workbench component', () => {
    expect(component).toBeTruthy();
    expect(component.activeTab).toBe('demographics');
  });

  it('adds and removes secondary ICD-10-CM POA rows', () => {
    component.addSecondaryDiagnosisCode();
    expect(component.draft.codingAndDrgAudit.secondaryIcd10CodesAndPoa.length).toBe(1);
    component.removeSecondaryDiagnosisCode(0);
    expect(component.draft.codingAndDrgAudit.secondaryIcd10CodesAndPoa.length).toBe(0);
  });

  it('navigates between audit form sections using nextTab and prevTab', () => {
    expect(component.currentTabIndex()).toBe(0);
    component.nextTab();
    expect(component.activeTab).toBe('ed_hp');
    component.prevTab();
    expect(component.activeTab).toBe('demographics');
  });

  it('populates draft fields from multi-image OCR scan', () => {
    component.ocrImages = [
      { fileName: 'page1.png', mimeType: 'image/png', imageBase64: 'data:image/png;base64,ZmFrZQ==' },
      { fileName: 'page2.png', mimeType: 'image/png', imageBase64: 'data:image/png;base64,ZmFrZTI=' }
    ];
    component.runOcrScanAndPopulate();
    expect(component.ocrRawText).toBe('Chief Complaint: Dyspnea');
    expect(component.draft.emergencyDepartment.chiefComplaint).toContain('Dyspnea');
  });

  it('requires saved audit before downloading PDF or DOCX report', () => {
    component.draft.id = '';
    component.downloadReport('pdf');
    expect(component.facade.errorMessage()).toContain('save the encounter audit');
  });
});
