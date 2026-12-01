import { Component, EventEmitter, Input, Output } from '@angular/core';
import { FormsModule } from '@angular/forms';

import { FieldInfoComponent, type FieldInfoKey } from './field-info.component';

@Component({
  selector: 'app-bulk-values-dialog',
  imports: [FieldInfoComponent, FormsModule],
  templateUrl: './bulk-values-dialog.component.html',
  styleUrl: './bulk-values-dialog.component.css'
})
export class BulkValuesDialogComponent {
  @Input() eyebrow = '';
  @Input({ required: true }) title = '';
  @Input({ required: true }) description = '';
  @Input({ required: true }) label = '';
  @Input() info: FieldInfoKey | null = null;
  @Input() placeholder = '';
  @Input() confirmLabel = 'Add';
  @Input() error = '';
  @Output() cancel = new EventEmitter<void>();
  @Output() valuesChange = new EventEmitter<void>();
  @Output() valuesSubmit = new EventEmitter<string>();

  protected values = '';
}
