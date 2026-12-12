import { CommonModule } from '@angular/common';
import { Component, OnInit, inject } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { CdiWorkbenchFacade } from '../../../core/application/facades/cdi-workbench.facade';

@Component({
  selector: 'app-guidelines-browser',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './guidelines-browser.component.html',
  styleUrl: './guidelines-browser.component.scss'
})
export class GuidelinesBrowserComponent implements OnInit {
  readonly facade = inject(CdiWorkbenchFacade);
  searchTerm = '';

  ngOnInit(): void {
    this.facade.refreshGuidelines();
  }

  search(): void {
    this.facade.refreshGuidelines(this.searchTerm);
  }
}
