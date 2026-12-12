import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { ApplicationConfig } from '@angular/core';
import { provideRouter } from '@angular/router';
import { routes } from './app.routes';
import {
  AUDIT_GATEWAY,
  GUIDELINE_GATEWAY,
  QUERY_GATEWAY,
  RULE_GATEWAY
} from './core/application/ports/gateways';
import { apiAuthInterceptor } from './infrastructure/http/api.interceptor';
import {
  HttpAuditGateway,
  HttpGuidelineGateway,
  HttpQueryGateway,
  HttpRuleGateway
} from './infrastructure/http/http-gateways';

export const appConfig: ApplicationConfig = {
  providers: [
    provideRouter(routes),
    provideHttpClient(withInterceptors([apiAuthInterceptor])),
    { provide: AUDIT_GATEWAY, useExisting: HttpAuditGateway },
    { provide: QUERY_GATEWAY, useExisting: HttpQueryGateway },
    { provide: RULE_GATEWAY, useExisting: HttpRuleGateway },
    { provide: GUIDELINE_GATEWAY, useExisting: HttpGuidelineGateway }
  ]
};
