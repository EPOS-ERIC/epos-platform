import { Component, EventEmitter, HostBinding, Input, Output } from '@angular/core';

import { AppIconComponent } from './app-icon.component';

@Component({
  selector: 'app-split-add-button',
  imports: [AppIconComponent],
  templateUrl: './split-add-button.component.html',
  styleUrl: './split-add-button.component.css'
})
export class SplitAddButtonComponent {
  @Input({ required: true }) primaryLabel = '';
  @Input({ required: true }) optionLabel = '';
  @Input() menuAriaLabel = 'More add options';
  @HostBinding('class.split-add--dark') @Input() dark = false;
  @Output() primaryAction = new EventEmitter<void>();
  @Output() optionAction = new EventEmitter<void>();

  protected menuOpen = false;

  protected runPrimaryAction(): void {
    this.menuOpen = false;
    this.primaryAction.emit();
  }

  protected runOptionAction(): void {
    this.menuOpen = false;
    this.optionAction.emit();
  }
}
