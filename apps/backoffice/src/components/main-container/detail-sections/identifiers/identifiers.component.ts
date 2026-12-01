import { Component, EventEmitter, Input, Output } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { FieldInfoComponent } from '../../../../shared/ui/field-info.component';

import type { DatasetPersistentIdentifierForm } from '../../../../models/dataset-detail-form';

@Component({
  selector: 'app-identifiers',
  imports: [FieldInfoComponent, FormsModule],
  templateUrl: './identifiers.component.html',
  styleUrl: './identifiers.component.css'
})
export class IdentifiersComponent {
  @Input() model: DatasetPersistentIdentifierForm[] = [];
  @Input() disabled = false;
  @Input() readonlyView = false;
  @Input() neutralAppearance = false;
  @Input() anchor = 'persistent-identifiers';
  @Input() title = 'Identifiers';
  @Input() subtitle = 'Type and identifier value pairs.';
  @Output() modelChange = new EventEmitter<DatasetPersistentIdentifierForm[]>();

  protected emitModelChange(): void {
    this.modelChange.emit(this.model);
  }

  protected isIncomplete(identifier: DatasetPersistentIdentifierForm): boolean {
    return Boolean(identifier.type.trim()) !== Boolean(identifier.value.trim());
  }

  protected isMissing(identifier: DatasetPersistentIdentifierForm, field: 'type' | 'value'): boolean {
    return this.isIncomplete(identifier) && !identifier[field].trim();
  }

  protected addItem(): void {
    if (this.disabled) {
      return;
    }

    this.model.push({ type: '', value: '' });
    this.emitModelChange();
  }

  protected removeItem(index: number): void {
    if (this.disabled) {
      return;
    }

    if (this.model.length === 1) {
      this.model[0] = { type: '', value: '' };
    } else {
      this.model.splice(index, 1);
    }

    this.emitModelChange();
  }
}
