import { CommonModule } from '@angular/common';
import { HttpClient } from '@angular/common/http';
import { Component, OnInit, inject } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { ActivatedRoute, Router } from '@angular/router';
import { environment } from '../../../../environments/environment';
import { CdiSessionService, CdiUserRole } from '../../../core/application/facades/cdi-session.service';
import { CdiWorkbenchFacade } from '../../../core/application/facades/cdi-workbench.facade';

@Component({
  selector: 'app-login',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './login.component.html',
  styleUrl: './login.component.scss'
})
export class LoginComponent implements OnInit {
  private readonly http = inject(HttpClient);
  private readonly session = inject(CdiSessionService);
  private readonly facade = inject(CdiWorkbenchFacade);
  private readonly router = inject(Router);
  private readonly route = inject(ActivatedRoute);

  username = '';
  password = '';
  totpCode = '';
  requires2fa = false;
  submitting = false;
  errorMsg: string | null = null;
  private returnUrl = '/dashboard';

  ngOnInit(): void {
    this.returnUrl = this.route.snapshot.queryParamMap.get('returnUrl') || '/dashboard';
    if (this.session.isAuthenticated()) {
      this.router.navigateByUrl(this.returnUrl);
    }
  }

  signIn(): void {
    this.errorMsg = null;
    if (!this.username.trim() || !this.password) {
      this.errorMsg = 'Username and password are required.';
      return;
    }

    this.submitting = true;
    this.http
      .post<{ token?: string; actor?: string; role?: CdiUserRole; requires2fa?: boolean }>(
        `${environment.apiBaseUrl}/auth/login`,
        {
          username: this.username.trim(),
          password: this.password,
          totpCode: this.totpCode.trim()
        }
      )
      .subscribe({
        next: (res) => {
          this.submitting = false;
          if (res.requires2fa) {
            this.requires2fa = true;
            return;
          }
          this.facade.resetWorkspace();
          this.session.setSession(res.actor || this.username.trim(), res.role || 'ADMIN', res.token ?? null);
          this.facade.loadInitialWorkspace();
          this.router.navigateByUrl(this.returnUrl);
        },
        error: (err) => {
          this.submitting = false;
          this.errorMsg = err?.error?.error ?? 'Invalid username, password, or 2FA code.';
        }
      });
  }
}
