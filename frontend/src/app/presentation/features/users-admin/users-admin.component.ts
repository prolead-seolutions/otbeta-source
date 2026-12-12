import { CommonModule } from '@angular/common';
import { HttpClient } from '@angular/common/http';
import { Component, OnInit, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { environment } from '../../../../environments/environment';
import { CdiUserRole } from '../../../core/application/facades/cdi-session.service';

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

  readonly users = signal<CdiUserSummary[]>([]);
  readonly roles: CdiUserRole[] = ['CDI_SPECIALIST', 'AUDITOR', 'CODING_LEAD', 'PROVIDER', 'ADMIN'];

  username = '';
  email = '';
  fullName = '';
  role: CdiUserRole = 'CDI_SPECIALIST';
  password = '';
  errorMsg = '';
  statusMsg = '';

  ngOnInit(): void {
    this.loadUsers();
  }

  loadUsers(): void {
    this.http.get<CdiUserSummary[]>(`${environment.apiBaseUrl}/users`).subscribe({
      next: (list) => this.users.set(list),
      error: (err) => (this.errorMsg = err?.error?.error ?? 'Failed to load users.')
    });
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
}
