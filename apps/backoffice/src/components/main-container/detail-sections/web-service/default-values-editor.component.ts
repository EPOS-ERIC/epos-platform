import { Component, EventEmitter, Input, Output } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { FieldInfoComponent } from '../../../../shared/ui/field-info.component';
import { ReadonlyFieldComponent } from '../../../../shared/ui/readonly-field.component';

@Component({
  selector: 'app-default-values-editor',
  imports: [FieldInfoComponent, FormsModule, ReadonlyFieldComponent],
  templateUrl: './default-values-editor.component.html',
  styleUrl: './default-values-editor.component.css'
})
export class DefaultValuesEditorComponent {
  @Input() values: string[] = [];
  @Input() kind: 'STRING' | 'INTEGER' | 'FLOAT' = 'STRING';
  @Input() allowMultiple = false;
  @Input() disabled = false;
  @Input() readonlyView = false;
  @Output() valuesChange = new EventEmitter<string[]>();

  protected displayedValues(): string[] {
    const values = this.values.length ? this.values : [''];
    return this.allowMultiple ? values : values.slice(0, 1);
  }

  protected validationMessage(value: string): string | null {
    const normalizedValue = value.trim().replace(',', '.');
    if (!normalizedValue || this.kind === 'STRING') return null;

    const numericValue = Number(normalizedValue);
    if (this.kind === 'INTEGER' && !Number.isInteger(numericValue)) {
      return 'Default value must be a valid integer.';
    }
    if (this.kind === 'FLOAT' && !Number.isFinite(numericValue)) {
      return 'Default value must be a valid float.';
    }
    return null;
  }

  protected updateValue(index: number, value: string): void {
    if (this.disabled || this.readonlyView) return;

    const values = [...this.displayedValues()];
    values[index] = value;
    this.valuesChange.emit(values);
  }

  protected addValue(): void {
    if (!this.disabled && !this.readonlyView && this.allowMultiple) {
      this.valuesChange.emit([...this.displayedValues(), '']);
    }
  }

  protected removeValue(index: number): void {
    if (!this.disabled && !this.readonlyView && this.allowMultiple && this.displayedValues().length > 1) {
      this.valuesChange.emit(this.displayedValues().filter((_, currentIndex) => currentIndex !== index));
    }
  }
}
