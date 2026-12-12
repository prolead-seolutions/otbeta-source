import { Injectable, computed, signal } from '@angular/core';

export type CdiUserRole = 'CDI_SPECIALIST' | 'AUDITOR' | 'CODING_LEAD' | 'PROVIDER' | 'ADMIN';

interface StoredSession {
  actor: string;
  role: CdiUserRole;
  bearerToken: string | null;
  authenticated: boolean;
  isDevSession?: boolean;
}

const SESSION_STORAGE_KEY = 'otbeta_cdi_session';

@Injectable({ providedIn: 'root' })
export class CdiSessionService {
  private readonly initial = this.loadFromStorage();

  readonly actor = signal<string>(this.initial.actor);
  readonly role = signal<CdiUserRole>(this.initial.role);
  readonly bearerToken = signal<string | null>(this.initial.bearerToken);
  readonly authenticated = signal<boolean>(this.initial.authenticated);
  readonly isDevSession = signal<boolean>(this.initial.isDevSession ?? false);

  readonly isAuthenticated = computed(() => this.authenticated());

  setSession(actor: string, role: CdiUserRole, bearerToken: string | null = null, isDevSession = false): void {
    this.actor.set(actor);
    this.role.set(role);
    this.bearerToken.set(bearerToken);
    this.authenticated.set(true);
    this.isDevSession.set(isDevSession);
    this.saveToStorage({ actor, role, bearerToken, authenticated: true, isDevSession });
  }

  logout(): void {
    this.actor.set('Guest');
    this.role.set('CDI_SPECIALIST');
    this.bearerToken.set(null);
    this.authenticated.set(false);
    this.isDevSession.set(false);
    try {
      sessionStorage.removeItem(SESSION_STORAGE_KEY);
    } catch {
      // Ignore storage errors in non-browser/test environments
    }
  }

  private loadFromStorage(): StoredSession {
    try {
      const raw = sessionStorage.getItem(SESSION_STORAGE_KEY);
      if (raw) {
        const parsed = JSON.parse(raw) as Partial<StoredSession>;
        if (parsed.authenticated && parsed.actor && parsed.role) {
          return {
            actor: parsed.actor,
            role: parsed.role,
            bearerToken: parsed.bearerToken ?? null,
            authenticated: true,
            isDevSession: parsed.isDevSession ?? false
          };
        }
      }
    } catch {
      // Ignore storage parse errors
    }
    return {
      actor: 'Guest',
      role: 'CDI_SPECIALIST',
      bearerToken: null,
      authenticated: false
    };
  }

  private saveToStorage(session: StoredSession): void {
    try {
      sessionStorage.setItem(SESSION_STORAGE_KEY, JSON.stringify(session));
    } catch {
      // Ignore storage errors
    }
  }
}
