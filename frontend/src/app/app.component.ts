import { CommonModule } from '@angular/common';
import { HttpClient } from '@angular/common/http';
import { Component, OnInit, inject } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { Router, RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import { environment } from '../environments/environment';
import { CdiSessionService, CdiUserRole } from './core/application/facades/cdi-session.service';
import { CdiWorkbenchFacade } from './core/application/facades/cdi-workbench.facade';

@Component({
  selector: 'app-root',
  standalone: true,
  imports: [CommonModule, FormsModule, RouterOutlet, RouterLink, RouterLinkActive],
  templateUrl: './app.component.html',
  styleUrl: './app.component.scss'
})
export class AppComponent implements OnInit {
  readonly facade = inject(CdiWorkbenchFacade);
  readonly session = inject(CdiSessionService);
  private readonly http = inject(HttpClient);
  private readonly router = inject(Router);

  readonly roles: CdiUserRole[] = ['CDI_SPECIALIST', 'AUDITOR', 'CODING_LEAD', 'PROVIDER', 'ADMIN'];

  twoFactorModalOpen = false;
  twoFactorSecret = '';
  twoFactorUri = '';
  twoFactorCode = '';
  twoFactorMessage = '';
  twoFactorError = '';
  twoFactorRecoveryCodes: string[] = [];
  currentPassword = '';
  newPassword = '';

  ngOnInit(): void {
    if (this.session.isAuthenticated()) {
      this.facade.loadInitialWorkspace();
    }
  }

  onRoleChange(role: CdiUserRole): void {
    if (!this.session.isDevSession()) {
      return;
    }
    this.session.setSession(this.session.actor(), role, this.session.bearerToken(), true);
  }

  signOut(): void {
    this.twoFactorModalOpen = false;
    this.http.post(`${environment.apiBaseUrl}/auth/logout`, {}).subscribe({
      next: () => {
        this.session.logout();
        this.router.navigate(['/login']);
      },
      error: () => {
        this.session.logout();
        this.router.navigate(['/login']);
      }
    });
  }

  toggle2FAModal(): void {
    this.twoFactorModalOpen = !this.twoFactorModalOpen;
    this.twoFactorMessage = '';
    this.twoFactorError = '';
  }

  setup2FA(): void {
    this.twoFactorError = '';
    this.twoFactorMessage = '';
    this.http
      .post<{ secret: string; otpauthUri: string }>(`${environment.apiBaseUrl}/auth/2fa/setup`, {})
      .subscribe({
        next: (res) => {
          this.twoFactorSecret = res.secret;
          this.twoFactorUri = res.otpauthUri;
        },
        error: (err) => {
          this.twoFactorError = err?.error?.error ?? 'Failed to generate 2FA secret.';
        }
      });
  }

  enable2FA(): void {
    this.twoFactorError = '';
    this.http
      .post<{ totpEnabled: boolean; recoveryCodes?: string[] }>(`${environment.apiBaseUrl}/auth/2fa/enable`, {
        code: this.twoFactorCode.trim()
      })
      .subscribe({
        next: (res) => {
          this.twoFactorMessage = 'Two-Factor Authentication (2FA) is now enabled. Save your recovery codes below!';
          this.twoFactorRecoveryCodes = res.recoveryCodes ?? [];
          this.twoFactorCode = '';
        },
        error: (err) => {
          this.twoFactorError = err?.error?.error ?? 'Invalid 2FA verification code.';
        }
      });
  }

  disable2FA(): void {
    this.twoFactorError = '';
    this.http
      .post<{ totpEnabled: boolean }>(`${environment.apiBaseUrl}/auth/2fa/disable`, {
        code: this.twoFactorCode.trim()
      })
      .subscribe({
        next: () => {
          this.twoFactorMessage = 'Two-Factor Authentication (2FA) has been disabled.';
          this.twoFactorSecret = '';
          this.twoFactorUri = '';
          this.twoFactorCode = '';
        },
        error: (err) => {
          this.twoFactorError = err?.error?.error ?? 'Invalid 2FA verification code.';
        }
      });
  }

  changePassword(): void {
    this.twoFactorError = '';
    this.twoFactorMessage = '';
    if (!this.currentPassword || this.newPassword.length < 8) {
      this.twoFactorError = 'Current password and a new password (>= 8 chars) are required.';
      return;
    }
    this.http
      .post(`${environment.apiBaseUrl}/auth/change-password`, {
        currentPassword: this.currentPassword,
        newPassword: this.newPassword
      })
      .subscribe({
        next: () => {
          this.twoFactorMessage = 'Password updated successfully.';
          this.currentPassword = '';
          this.newPassword = '';
        },
        error: (err) => {
          this.twoFactorError = err?.error?.error ?? 'Failed to update password.';
        }
      });
  }
}
