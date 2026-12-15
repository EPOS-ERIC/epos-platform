import { Component, EventEmitter, Input, Output } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { FieldInfoComponent } from '../../../../shared/ui/field-info.component';
import { ReadonlyFieldComponent } from '../../../../shared/ui/readonly-field.component';
import { BulkValuesDialogComponent } from '../../../../shared/ui/bulk-values-dialog.component';

import { AppIconComponent } from '../../../../shared/ui/app-icon.component';
import { SplitAddButtonComponent } from '../../../../shared/ui/split-add-button.component';
import type { DatasetEnumOptionForm } from '../../../../models/dataset-detail-form';

@Component({
  selector: 'app-allowed-values-editor',
  imports: [AppIconComponent, BulkValuesDialogComponent, FieldInfoComponent, FormsModule, ReadonlyFieldComponent, SplitAddButtonComponent],
  templateUrl: './allowed-values-editor.component.html',
  styleUrl: './allowed-values-editor.component.css'
})
export class AllowedValuesEditorComponent {
  @Input() values: DatasetEnumOptionForm[] = [];
  @Input() kind: 'STRING' | 'INTEGER' | 'FLOAT' = 'STRING';
  @Input() defaultValue: string[] = [];
  @Input() allowMultiple = false;
  @Input() disabled = false;
  @Input() readonlyView = false;
  @Output() valuesChange = new EventEmitter<DatasetEnumOptionForm[]>();
  @Output() defaultValueChange = new EventEmitter<string[]>();

  protected searchQuery = '';
  protected bulkDialogOpen = false;
  protected bulkValuesError = '';

  protected filteredValues(): Array<{ option: DatasetEnumOptionForm; index: number }> {
    const query = this.searchQuery.trim().toLocaleLowerCase();

    return this.values
      .map((option, index) => ({ option, index }))
      .filter(({ option }) => !query || [option.value, option.label]
        .some((value) => value.toLocaleLowerCase().includes(query)));
  }

  protected defaultOutsideAllowedValues(): boolean {
    const defaults = this.defaultValue.filter((value) => value.trim());
    if (!this.values.length || !defaults.length) {
      return false;
    }

    if (this.kind === 'STRING') {
      return defaults.some((value) => !this.values.some((option) => option.value === value));
    }

    return defaults.some((value) => {
      const defaultValue = Number(value.replace(',', '.'));
      return Number.isFinite(defaultValue)
        && !this.values.some((option) => Number(option.value.replace(',', '.')) === defaultValue);
    });
  }

  protected updateValue(index: number, value: string, input: HTMLInputElement): void {
    if (this.readonlyView) return;
    if (value.trim() && this.values.some(
      (option, currentIndex) => currentIndex !== index && this.optionKey(option.value) === this.optionKey(value)
    )) {
      input.value = this.values[index]?.value ?? '';
      return;
    }

    const previousValue = this.values[index]?.value ?? '';
    this.valuesChange.emit(this.values.map((option, currentIndex) => currentIndex === index ? { ...option, value } : option));
    if (this.isDefaultValue(previousValue)) {
      this.defaultValueChange.emit(this.defaultValue.map((currentValue) =>
        this.optionKey(currentValue) === this.optionKey(previousValue) ? value : currentValue
      ));
    }
  }

  protected updateLabel(index: number, label: string): void {
    if (this.readonlyView) return;
    this.valuesChange.emit(this.values.map((option, currentIndex) => currentIndex === index ? { ...option, label } : option));
  }

  protected removeValue(index: number): void {
    if (this.disabled || this.readonlyView) {
      return;
    }

    const removedValue = this.values[index]?.value ?? '';
    this.valuesChange.emit(this.values.filter((_, currentIndex) => currentIndex !== index));
    if (removedValue.trim() && this.isDefaultValue(removedValue)) {
      this.defaultValueChange.emit(this.defaultValue.filter(
        (value) => this.optionKey(value) !== this.optionKey(removedValue)
      ));
    }
  }

  protected isDefaultValue(value: string): boolean {
    if (!value.trim()) return false;
    const defaults = this.allowMultiple ? this.defaultValue : this.defaultValue.slice(0, 1);
    return defaults.some((defaultValue) => this.optionKey(defaultValue) === this.optionKey(value));
  }

  protected toggleDefaultValue(value: string, checked: boolean): void {
    if (this.disabled || this.readonlyView || !value.trim()) return;
    const valueKey = this.optionKey(value);
    const remainingDefaults = this.defaultValue.filter(
      (defaultValue) => this.optionKey(defaultValue) !== valueKey
    );
    this.defaultValueChange.emit(
      checked ? (this.allowMultiple ? [...remainingDefaults, value] : [value]) : remainingDefaults
    );
  }

  protected addOption(): void {
    if (this.disabled || this.readonlyView) {
      return;
    }

    this.valuesChange.emit([...this.values, { value: '', label: '' }]);
  }

  protected openBulkDialog(): void {
    if (this.disabled || this.readonlyView) {
      return;
    }

    this.bulkValuesError = '';
    this.bulkDialogOpen = true;
  }

  protected closeBulkDialog(): void {
    this.bulkDialogOpen = false;
    this.bulkValuesError = '';
  }

  protected addMultipleOptions(values: string): void {
    const parsedValues = values
      .split(/[\r\n,]+/)
      .map((value) => value.trim())
      .filter(Boolean);

    if (!parsedValues.length) {
      this.bulkValuesError = 'Enter at least one option.';
      return;
    }

    if (this.kind === 'INTEGER' && parsedValues.some((value) => !Number.isInteger(Number(value)))) {
      this.bulkValuesError = 'Integer options must be whole numbers.';
      return;
    }

    if (this.kind === 'FLOAT' && parsedValues.some((value) => !Number.isFinite(Number(value)))) {
      this.bulkValuesError = 'Float options must be valid numbers. Use a dot for decimals.';
      return;
    }

    const knownValues = new Set(this.values
      .filter((option) => option.value.trim())
      .map((option) => this.optionKey(option.value)));
    const duplicate = parsedValues.find((value) => {
      const key = this.optionKey(value);
      if (knownValues.has(key)) {
        return true;
      }
      knownValues.add(key);
      return false;
    });
    if (duplicate) {
      this.bulkValuesError = `The option "${duplicate}" already exists.`;
      return;
    }

    this.valuesChange.emit([
      ...this.values,
      ...parsedValues.map((value) => ({ value, label: '' })),
    ]);
    this.closeBulkDialog();
  }

  private optionKey(value: string): string {
    const trimmedValue = value.trim();
    if (this.kind === 'STRING') {
      return trimmedValue;
    }

    return String(Number(trimmedValue.replace(',', '.')));
  }
}
