import { CommonModule } from '@angular/common';
import { HttpClient } from '@angular/common/http';
import { Component, OnInit, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { environment } from '../../../../environments/environment';
import { CdiUserRole } from '../../../core/application/facades/cdi-session.service';
import { CdiWorkbenchFacade } from '../../../core/application/facades/cdi-workbench.facade';

export interface CdiUserSummary {
  id: string;
  username: string;
  email: string;
  fullName: string;
  role: CdiUserRole;
  totpEnabled: boolean;
  isSuperuser: boolean;
  active: boolean;
  createdAt: string;
}

@Component({
  selector: 'app-users-admin',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './users-admin.component.html',
  styleUrl: './users-admin.component.scss'
})
export class UsersAdminComponent implements OnInit {
  private readonly http = inject(HttpClient);
  readonly facade = inject(CdiWorkbenchFacade);

  readonly users = signal<CdiUserSummary[]>([]);
  readonly roles: CdiUserRole[] = ['CDI_SPECIALIST', 'AUDITOR', 'CODING_LEAD', 'PROVIDER', 'ADMIN'];

  activeTab: 'accounts' | 'create' | 'audit-log' = 'accounts';
  searchTerm = '';
  username = '';
  email = '';
  fullName = '';
  role: CdiUserRole = 'CDI_SPECIALIST';
  password = '';
  resetTargetUser: CdiUserSummary | null = null;
  resetPasswordValue = '';
  errorMsg = '';
  statusMsg = '';

  ngOnInit(): void {
    this.loadUsers();
    this.facade.loadPhiAccessLogs();
  }

  loadUsers(): void {
    this.http.get<CdiUserSummary[]>(`${environment.apiBaseUrl}/users`).subscribe({
      next: (list) => this.users.set(list),
      error: (err) => (this.errorMsg = err?.error?.error ?? 'Failed to load users.')
    });
  }

  filteredUsers(): CdiUserSummary[] {
    const q = this.searchTerm.trim().toLowerCase();
    if (!q) {
      return this.users();
    }
    return this.users().filter(
      (u) =>
        u.username.toLowerCase().includes(q) ||
        u.fullName.toLowerCase().includes(q) ||
        u.email.toLowerCase().includes(q) ||
        u.role.toLowerCase().includes(q)
    );
  }

  setTab(tab: 'accounts' | 'create' | 'audit-log'): void {
    this.activeTab = tab;
    this.errorMsg = '';
    if (tab === 'audit-log') {
      this.facade.loadPhiAccessLogs();
    }
  }

  createUser(): void {
    this.errorMsg = '';
    this.statusMsg = '';
    this.http
      .post<CdiUserSummary>(`${environment.apiBaseUrl}/users`, {
        username: this.username.trim(),
        email: this.email.trim(),
        fullName: this.fullName.trim(),
        role: this.role,
        password: this.password
      })
      .subscribe({
        next: (created) => {
          this.statusMsg = `Created user ${created.username} (${created.role}).`;
          this.username = '';
          this.email = '';
          this.fullName = '';
          this.password = '';
          this.activeTab = 'accounts';
          this.loadUsers();
        },
        error: (err) => {
          this.errorMsg = err?.error?.error ?? 'Failed to create user.';
        }
      });
  }

  toggleActive(user: CdiUserSummary): void {
    this.errorMsg = '';
    this.http
      .patch(`${environment.apiBaseUrl}/users/${user.id}/status`, { active: !user.active })
      .subscribe({
        next: () => this.loadUsers(),
        error: (err) => (this.errorMsg = err?.error?.error ?? 'Failed to update user status.')
      });
  }

  openPasswordReset(user: CdiUserSummary): void {
    this.resetTargetUser = user;
    this.resetPasswordValue = '';
    this.errorMsg = '';
    this.statusMsg = '';
  }

  submitPasswordReset(): void {
    if (!this.resetTargetUser) {
      return;
    }
    this.errorMsg = '';
    this.statusMsg = '';
    this.http
      .post(`${environment.apiBaseUrl}/users/${this.resetTargetUser.id}/reset-password`, {
        password: this.resetPasswordValue
      })
      .subscribe({
        next: () => {
          this.statusMsg = `Password reset for ${this.resetTargetUser?.username}.`;
          this.resetTargetUser = null;
          this.resetPasswordValue = '';
        },
        error: (err) => {
          this.errorMsg = err?.error?.error ?? 'Failed to reset password (min 8 chars).';
        }
      });
  }

  reset2FA(user: CdiUserSummary): void {
    this.errorMsg = '';
    this.statusMsg = '';
    this.http.post(`${environment.apiBaseUrl}/users/${user.id}/reset-2fa`, {}).subscribe({
      next: () => {
        this.statusMsg = `2FA disabled/reset for ${user.username}.`;
        this.loadUsers();
      },
      error: (err) => (this.errorMsg = err?.error?.error ?? 'Failed to reset 2FA.')
    });
  }
}
