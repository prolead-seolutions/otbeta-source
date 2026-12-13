import { Routes } from '@angular/router';
import { authGuard, roleGuard } from './core/application/guards/auth.guard';
import { LoginComponent } from './presentation/features/login/login.component';

export const routes: Routes = [
  { path: 'login', component: LoginComponent },
  { path: '', redirectTo: 'audits', pathMatch: 'full' },
  {
    path: 'dashboard',
    loadComponent: () =>
      import('./presentation/features/dashboard/dashboard.component').then((m) => m.DashboardComponent),
    canActivate: [authGuard, roleGuard],
    data: { roles: ['CDI_SPECIALIST', 'AUDITOR', 'CODING_LEAD', 'PROVIDER', 'ADMIN'] }
  },
  {
    path: 'audits',
    loadComponent: () =>
      import('./presentation/features/audit-workbench/audit-workbench.component').then(
        (m) => m.AuditWorkbenchComponent
      ),
    canActivate: [authGuard, roleGuard],
    data: { roles: ['CDI_SPECIALIST', 'AUDITOR', 'CODING_LEAD', 'PROVIDER', 'ADMIN'] }
  },
  {
    path: 'queries',
    loadComponent: () =>
      import('./presentation/features/query-compliance/query-compliance.component').then(
        (m) => m.QueryComplianceComponent
      ),
    canActivate: [authGuard, roleGuard],
    data: { roles: ['CDI_SPECIALIST', 'AUDITOR', 'CODING_LEAD', 'PROVIDER', 'ADMIN'] }
  },
  {
    path: 'provider-inbox',
    loadComponent: () =>
      import('./presentation/features/provider-inbox/provider-inbox.component').then(
        (m) => m.ProviderInboxComponent
      ),
    canActivate: [authGuard, roleGuard],
    data: { roles: ['PROVIDER', 'CDI_SPECIALIST', 'CODING_LEAD', 'ADMIN'] }
  },
  {
    path: 'rules',
    loadComponent: () =>
      import('./presentation/features/rules-catalog/rules-catalog.component').then(
        (m) => m.RulesCatalogComponent
      ),
    canActivate: [authGuard, roleGuard],
    data: { roles: ['CDI_SPECIALIST', 'AUDITOR', 'CODING_LEAD', 'ADMIN'] }
  },
  {
    path: 'guidelines',
    loadComponent: () =>
      import('./presentation/features/guidelines-browser/guidelines-browser.component').then(
        (m) => m.GuidelinesBrowserComponent
      ),
    canActivate: [authGuard, roleGuard],
    data: { roles: ['CDI_SPECIALIST', 'AUDITOR', 'CODING_LEAD', 'PROVIDER', 'ADMIN'] }
  },
  {
    path: 'users',
    loadComponent: () =>
      import('./presentation/features/users-admin/users-admin.component').then((m) => m.UsersAdminComponent),
    canActivate: [authGuard, roleGuard],
    data: { roles: ['ADMIN'] }
  },
  {
    path: 'account-security',
    loadComponent: () =>
      import('./presentation/features/account-security/account-security.component').then(
        (m) => m.AccountSecurityComponent
      ),
    canActivate: [authGuard]
  },
  { path: '**', redirectTo: 'audits' }
];
