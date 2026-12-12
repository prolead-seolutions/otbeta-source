import { CommonModule } from '@angular/common';
import { Component, OnInit, computed, inject } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { CdiWorkbenchFacade } from '../../../core/application/facades/cdi-workbench.facade';
import { PhysicianQuery } from '../../../core/domain/cdi-engine.model';

@Component({
  selector: 'app-provider-inbox',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './provider-inbox.component.html',
  styleUrl: './provider-inbox.component.scss'
})
export class ProviderInboxComponent implements OnInit {
  readonly facade = inject(CdiWorkbenchFacade);

  readonly inboxQueries = computed(() =>
    this.facade.queries().filter((q) => q.status === 'sent_to_provider' || q.status === 'approved')
  );

  selectedOption: Record<string, string> = {};
  customNotes: Record<string, string> = {};

  ngOnInit(): void {
    this.facade.refreshQueries();
  }

  submitResponse(query: PhysicianQuery): void {
    const choice = (this.selectedOption[query.id] ?? '').trim();
    const notes = (this.customNotes[query.id] ?? '').trim();
    const combined = choice && notes ? `${choice} — ${notes}` : choice || notes;
    if (!combined) {
      this.facade.errorMessage.set('Please select an option or enter a clinical response before submitting.');
      return;
    }
    this.facade.recordProviderResponse(query.id, combined);
    delete this.selectedOption[query.id];
    delete this.customNotes[query.id];
  }
}
