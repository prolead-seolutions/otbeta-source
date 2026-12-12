import { Inject, Injectable, signal } from '@angular/core';
import { catchError, finalize, forkJoin, of, tap } from 'rxjs';
import { CDIRule, GuidelineReference } from '../../domain/cdi-engine.model';
import {
  GUIDELINE_GATEWAY,
  GuidelineGateway,
  RULE_GATEWAY,
  RuleGateway
} from '../ports/gateways';

@Injectable({ providedIn: 'root' })
export class RuleCatalogFacade {
  readonly rules = signal<CDIRule[]>([]);
  readonly guidelines = signal<GuidelineReference[]>([]);
  readonly loading = signal<boolean>(false);

  constructor(
    @Inject(RULE_GATEWAY) private readonly ruleGateway: RuleGateway,
    @Inject(GUIDELINE_GATEWAY) private readonly guidelineGateway: GuidelineGateway
  ) {}

  refreshRules(): void {
    this.ruleGateway
      .listRules(false)
      .pipe(catchError(() => of([])))
      .subscribe((list) => this.rules.set(list));
  }

  refreshGuidelines(search?: string): void {
    this.guidelineGateway
      .listGuidelines(search)
      .pipe(catchError(() => of([])))
      .subscribe((list) => this.guidelines.set(list));
  }

  importRules(rules: CDIRule[], onDone?: (count: number) => void): void {
    if (!rules || rules.length === 0) {
      return;
    }
    this.loading.set(true);
    forkJoin(rules.map((r) => this.ruleGateway.saveRule(r).pipe(catchError(() => of(null)))))
      .pipe(
        tap((saved) => {
          this.refreshRules();
          onDone?.(saved.filter(Boolean).length);
        }),
        finalize(() => this.loading.set(false))
      )
      .subscribe();
  }
}
