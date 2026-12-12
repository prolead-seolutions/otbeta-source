import { Routes } from '@angular/router';
import { authGuard, roleGuard } from './core/application/guards/auth.guard';
import { AuditWorkbenchComponent } from './presentation/features/audit-workbench/audit-workbench.component';
import { DashboardComponent } from './presentation/features/dashboard/dashboard.component';
import { GuidelinesBrowserComponent } from './presentation/features/guidelines-browser/guidelines-browser.component';
import { LoginComponent } from './presentation/features/login/login.component';
import { ProviderInboxComponent } from './presentation/features/provider-inbox/provider-inbox.component';
import { QueryComplianceComponent } from './presentation/features/query-compliance/query-compliance.component';
import { RulesCatalogComponent } from './presentation/features/rules-catalog/rules-catalog.component';
import { UsersAdminComponent } from './presentation/features/users-admin/users-admin.component';

export const routes: Routes = [
  { path: 'login', component: LoginComponent },
  { path: '', redirectTo: 'dashboard', pathMatch: 'full' },
  {
    path: 'dashboard',
    component: DashboardComponent,
    canActivate: [authGuard, roleGuard],
    data: { roles: ['CDI_SPECIALIST', 'AUDITOR', 'CODING_LEAD', 'PROVIDER', 'ADMIN'] }
  },
  {
    path: 'audits',
    component: AuditWorkbenchComponent,
    canActivate: [authGuard, roleGuard],
    data: { roles: ['CDI_SPECIALIST', 'AUDITOR', 'CODING_LEAD', 'PROVIDER', 'ADMIN'] }
  },
  {
    path: 'queries',
    component: QueryComplianceComponent,
    canActivate: [authGuard, roleGuard],
    data: { roles: ['CDI_SPECIALIST', 'AUDITOR', 'CODING_LEAD', 'PROVIDER', 'ADMIN'] }
  },
  {
    path: 'provider-inbox',
    component: ProviderInboxComponent,
    canActivate: [authGuard, roleGuard],
    data: { roles: ['PROVIDER', 'CDI_SPECIALIST', 'CODING_LEAD', 'ADMIN'] }
  },
  {
    path: 'rules',
    component: RulesCatalogComponent,
    canActivate: [authGuard, roleGuard],
    data: { roles: ['CDI_SPECIALIST', 'AUDITOR', 'CODING_LEAD', 'ADMIN'] }
  },
  {
    path: 'guidelines',
    component: GuidelinesBrowserComponent,
    canActivate: [authGuard, roleGuard],
    data: { roles: ['CDI_SPECIALIST', 'AUDITOR', 'CODING_LEAD', 'PROVIDER', 'ADMIN'] }
  },
  {
    path: 'users',
    component: UsersAdminComponent,
    canActivate: [authGuard, roleGuard],
    data: { roles: ['ADMIN'] }
  },
  { path: '**', redirectTo: 'dashboard' }
];
