import { CommonModule } from '@angular/common';
import { HttpClient } from '@angular/common/http';
import { Component, ElementRef, HostListener, OnInit, inject } from '@angular/core';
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
  private readonly hostEl = inject(ElementRef<HTMLElement>);

  readonly roles: CdiUserRole[] = ['CDI_SPECIALIST', 'AUDITOR', 'CODING_LEAD', 'PROVIDER', 'ADMIN'];

  navMenuOpen = false;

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
    this.http.post(`${environment.apiBaseUrl}/auth/logout`, {}).subscribe({
      next: () => {
        this.facade.resetWorkspace();
        this.session.logout();
        this.router.navigate(['/login']);
      },
      error: () => {
        this.facade.resetWorkspace();
        this.session.logout();
        this.router.navigate(['/login']);
      }
    });
  }

  toggleNavMenu(event: Event): void {
    event.stopPropagation();
    this.navMenuOpen = !this.navMenuOpen;
  }

  closeNavMenu(): void {
    this.navMenuOpen = false;
  }

  @HostListener('document:click', ['$event'])
  onDocumentClick(event: Event): void {
    if (!this.navMenuOpen) {
      return;
    }
    const target = event.target as Node | null;
    if (target && !this.hostEl.nativeElement.querySelector('.nav-dropdown')?.contains(target)) {
      this.navMenuOpen = false;
    }
  }
}
