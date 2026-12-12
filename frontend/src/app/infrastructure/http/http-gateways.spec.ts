import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { environment } from '../../../environments/environment';
import { CdiSessionService } from '../../core/application/facades/cdi-session.service';
import { createEmptyAudit } from '../../core/domain/audit.model';
import { apiAuthInterceptor } from './api.interceptor';
import { HttpAuditGateway, HttpQueryGateway } from './http-gateways';

describe('HTTP Gateways & Auth Interceptor', () => {
  let auditGateway: HttpAuditGateway;
  let queryGateway: HttpQueryGateway;
  let httpMock: HttpTestingController;
  let session: CdiSessionService;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(withInterceptors([apiAuthInterceptor])),
        provideHttpClientTesting(),
        HttpAuditGateway,
        HttpQueryGateway,
        CdiSessionService
      ]
    });

    auditGateway = TestBed.inject(HttpAuditGateway);
    queryGateway = TestBed.inject(HttpQueryGateway);
    httpMock = TestBed.inject(HttpTestingController);
    session = TestBed.inject(CdiSessionService);
  });

  afterEach(() => {
    httpMock.verify();
  });

  it('attaches X-CDI-Actor, X-CDI-Role, and Bearer token headers when set', () => {
    session.setSession('Dr. Reviewer', 'CODING_LEAD', 'jwt-token-123');

    auditGateway.listAudits().subscribe();

    const req = httpMock.expectOne(`${environment.apiBaseUrl}/audits`);
    expect(req.request.method).toBe('GET');
    expect(req.request.headers.get('X-CDI-Actor')).toBe('Dr. Reviewer');
    expect(req.request.headers.get('X-CDI-Role')).toBe('CODING_LEAD');
    expect(req.request.headers.get('Authorization')).toBe('Bearer jwt-token-123');
    req.flush([]);
  });

  it('posts coding validation payload and fetches query audit history', () => {
    const audit = createEmptyAudit();
    auditGateway.validateCoding(audit).subscribe();
    const valReq = httpMock.expectOne(`${environment.apiBaseUrl}/coding/validate`);
    expect(valReq.request.method).toBe('POST');
    valReq.flush({ auditId: '', valid: true, issues: [], suggestedLinkages: [], checkedAt: '' });

    queryGateway.getQueryHistory('qry_123').subscribe();
    const histReq = httpMock.expectOne(`${environment.apiBaseUrl}/queries/qry_123/history`);
    expect(histReq.request.method).toBe('GET');
    histReq.flush([]);
  });
});
