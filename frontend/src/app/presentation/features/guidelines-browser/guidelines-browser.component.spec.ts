import { ComponentFixture, TestBed } from '@angular/core/testing';
import { of } from 'rxjs';
import {
  AUDIT_GATEWAY,
  GUIDELINE_GATEWAY,
  QUERY_GATEWAY,
  RULE_GATEWAY
} from '../../../core/application/ports/gateways';
import { GuidelinesBrowserComponent } from './guidelines-browser.component';

describe('GuidelinesBrowserComponent', () => {
  let fixture: ComponentFixture<GuidelinesBrowserComponent>;
  let component: GuidelinesBrowserComponent;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [GuidelinesBrowserComponent],
      providers: [
        { provide: AUDIT_GATEWAY, useValue: { listAudits: () => of([]) } },
        { provide: QUERY_GATEWAY, useValue: { listQueries: () => of([]), getQueryHistory: () => of([]) } },
        { provide: RULE_GATEWAY, useValue: { listRules: () => of([]), saveRule: () => of(null) } },
        {
          provide: GUIDELINE_GATEWAY,
          useValue: {
            listGuidelines: () =>
              of([
                {
                  id: 'gd_sepsis',
                  sectionCode: 'Sec. I.C.1.d',
                  title: 'Sepsis, Severe Sepsis, and Septic Shock',
                  fiscalYear: 'FY 2027',
                  effectivePeriod: 'Oct 1, 2026 – Sep 30, 2027',
                  pageRange: 'pp. 23-27',
                  summary: 'Sepsis coding rules.',
                  keyRules: ['Urosepsis requires query.'],
                  cdiTriggers: ['Urosepsis']
                }
              ]),
            listPhiLogs: () => of([])
          }
        }
      ]
    }).compileComponents();

    fixture = TestBed.createComponent(GuidelinesBrowserComponent);
    component = fixture.componentInstance;
    fixture.detectChanges();
  });

  it('renders FY 2027 guideline cards cleanly', () => {
    expect(component).toBeTruthy();
    expect(component.facade.guidelines().length).toBe(1);
  });
});
