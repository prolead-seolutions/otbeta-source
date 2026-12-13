import { CommonModule } from '@angular/common';
import { HttpClient } from '@angular/common/http';
import { Component, OnInit, inject } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { environment } from '../../../../environments/environment';
import { CdiSessionService } from '../../../core/application/facades/cdi-session.service';
import { generateQrCodeDataUrl } from '../../shared/qr-code.util';

@Component({
  selector: 'app-account-security',
  standalone: true,
  imports: [CommonModule, FormsModule, RouterLink],
  templateUrl: './account-security.component.html',
  styleUrl: './account-security.component.scss'
})
export class AccountSecurityComponent implements OnInit {
  readonly session = inject(CdiSessionService);
  private readonly http = inject(HttpClient);

  totpEnabled: boolean | null = null;
  secretCopied = false;
  twoFactorSecret = '';
  twoFactorUri = '';
  twoFactorQrDataUrl = '';
  twoFactorCode = '';
  twoFactorRecoveryCodes: string[] = [];
  twoFactorMessage = '';
  twoFactorError = '';

  currentPassword = '';
  newPassword = '';
  confirmPassword = '';
  passwordMessage = '';
  passwordError = '';

  ngOnInit(): void {
    this.http
      .get<{ totpEnabled?: boolean }>(`${environment.apiBaseUrl}/auth/me`)
      .subscribe({
        next: (res) => {
          this.totpEnabled = Boolean(res.totpEnabled);
        },
        error: () => {
          this.totpEnabled = null;
        }
      });
  }

  copySecret(): void {
    if (!this.twoFactorSecret) {
      return;
    }
    navigator.clipboard?.writeText(this.twoFactorSecret).then(() => {
      this.secretCopied = true;
      setTimeout(() => {
        this.secretCopied = false;
      }, 2000);
    });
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
          try {
            this.twoFactorQrDataUrl = generateQrCodeDataUrl(res.otpauthUri);
          } catch {
            this.twoFactorQrDataUrl = '';
          }
        },
        error: (err) => {
          this.twoFactorError = err?.error?.error ?? 'Failed to generate 2FA secret.';
        }
      });
  }

  enable2FA(): void {
    this.twoFactorError = '';
    this.twoFactorMessage = '';
    this.http
      .post<{ totpEnabled: boolean; recoveryCodes?: string[] }>(`${environment.apiBaseUrl}/auth/2fa/enable`, {
        code: this.twoFactorCode.trim()
      })
      .subscribe({
        next: (res) => {
          this.totpEnabled = true;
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
    this.twoFactorMessage = '';
    this.http
      .post<{ totpEnabled: boolean }>(`${environment.apiBaseUrl}/auth/2fa/disable`, {
        code: this.twoFactorCode.trim()
      })
      .subscribe({
        next: () => {
          this.totpEnabled = false;
          this.twoFactorMessage = 'Two-Factor Authentication (2FA) has been disabled.';
          this.twoFactorSecret = '';
          this.twoFactorUri = '';
          this.twoFactorQrDataUrl = '';
          this.twoFactorCode = '';
          this.twoFactorRecoveryCodes = [];
        },
        error: (err) => {
          this.twoFactorError = err?.error?.error ?? 'Invalid 2FA verification code.';
        }
      });
  }

  changePassword(): void {
    this.passwordError = '';
    this.passwordMessage = '';
    if (!this.currentPassword || this.newPassword.length < 8) {
      this.passwordError = 'Current password and a new password (>= 8 characters) are required.';
      return;
    }
    if (this.newPassword !== this.confirmPassword) {
      this.passwordError = 'New password and confirmation do not match.';
      return;
    }
    this.http
      .post(`${environment.apiBaseUrl}/auth/change-password`, {
        currentPassword: this.currentPassword,
        newPassword: this.newPassword
      })
      .subscribe({
        next: () => {
          this.passwordMessage = 'Password updated successfully.';
          this.currentPassword = '';
          this.newPassword = '';
          this.confirmPassword = '';
        },
        error: (err) => {
          this.passwordError = err?.error?.error ?? 'Failed to update password.';
        }
      });
  }
}
