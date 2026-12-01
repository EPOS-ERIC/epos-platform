import { Component, HostBinding, Input } from '@angular/core';

import { FieldInfoComponent, type FieldInfoKey } from './field-info.component';

@Component({
  selector: 'app-readonly-field',
  imports: [FieldInfoComponent],
  templateUrl: './readonly-field.component.html',
  styleUrl: './readonly-field.component.css'
})
export class ReadonlyFieldComponent {
  @Input({ required: true }) label = '';
  @Input() value: string | number | boolean | readonly string[] | null | undefined = '';
  @Input() info: FieldInfoKey | null = null;
  @Input() multiline = false;
  @HostBinding('class.detail-field--full') @Input() full = false;

  protected get displayValue(): string {
    if (Array.isArray(this.value)) return this.value.length ? this.value.join(', ') : 'Not specified';
    if (typeof this.value === 'boolean') return this.value ? 'Yes' : 'No';
    if (this.value === null || this.value === undefined || String(this.value).trim() === '') return 'Not specified';
    return String(this.value);
  }
}
