import { Component, EventEmitter, Input, Output } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { FieldInfoComponent } from '../../../../shared/ui/field-info.component';
import { ReadonlyFieldComponent } from '../../../../shared/ui/readonly-field.component';

import type { DatasetEnumOptionForm, DatasetWebServiceScalarParameterForm } from '../../../../models/dataset-detail-form';
import { enumLabel } from '../../../../shared/enum-label';
import { utcDateTimeDisplayValue } from '../../../../shared/utc-date-time';
import { AllowedValuesEditorComponent } from './allowed-values-editor.component';
import { DefaultValuesEditorComponent } from './default-values-editor.component';

type ScalarParameterKind = DatasetWebServiceScalarParameterForm['kind'];

// Component for scalarParameter type 
// (= parameters used inside of the Template parameters; do not have 'location', 'explode' and 'multiple_values' (but they have enum for options) properties)
@Component({
  selector: 'app-scalar-parameters-editor',
  imports: [AllowedValuesEditorComponent, DefaultValuesEditorComponent, FieldInfoComponent, FormsModule, ReadonlyFieldComponent],
  templateUrl: './scalar-parameters-editor.component.html',
  styleUrl: './scalar-parameters-editor.component.css'
})
export class ScalarParametersEditorComponent {
  protected readonly enumLabel = enumLabel;
  protected readonly utcDateTimeDisplayValue = utcDateTimeDisplayValue;
  @Input() model: DatasetWebServiceScalarParameterForm[] = [];
  @Input() disabled = false;
  @Input() readonlyView = false;
  @Input() dynamic = false;
  @Output() modelChange = new EventEmitter<DatasetWebServiceScalarParameterForm[]>();

  protected readonly kinds: readonly ScalarParameterKind[] = ['STRING', 'BOOLEAN', 'INTEGER', 'FLOAT', 'DATETIME'];
  protected readonly standardRoles = ['', 'FORMAT', 'START_DATE', 'END_DATE', 'MIN_LON', 'MAX_LON', 'MIN_LAT', 'MAX_LAT'] as const;
  protected selectedKind: ScalarParameterKind = 'STRING';

  protected emitModelChange(): void {
    this.modelChange.emit(this.model);
  }

  protected roles(): readonly DatasetWebServiceScalarParameterForm['role'][] {
    return this.dynamic
      ? [...this.standardRoles, 'LONGITUDE', 'LATITUDE']
      : this.standardRoles;
  }

  protected updateParameterName(
    parameter: DatasetWebServiceScalarParameterForm,
    name: string,
    input: HTMLInputElement
  ): void {
    const normalizedName = name.trim().toLocaleLowerCase();
    const duplicate = normalizedName && this.model.some(
      (candidate) => candidate !== parameter && candidate.name.trim().toLocaleLowerCase() === normalizedName
    );
    if (duplicate) {
      input.value = parameter.name;
      return;
    }

    parameter.name = name;
    this.emitModelChange();
  }

  protected addParameter(): void {
    if (!this.disabled && !this.readonlyView) {
      this.modelChange.emit([...this.model, this.createParameter(this.selectedKind)]);
    }
  }

  protected removeParameter(index: number): void {
    if (!this.disabled && !this.readonlyView) {
      this.modelChange.emit(
        this.model
          .filter((_, currentIndex) => currentIndex !== index)
          .map((parameter, position) => ({ ...parameter, position }))
      );
    }
  }

  protected moveParameterToPosition(
    parameter: DatasetWebServiceScalarParameterForm,
    displayedPosition: number | null
  ): void {
    if (displayedPosition === null || !Number.isFinite(displayedPosition)) return;

    const sourceIndex = this.model.indexOf(parameter);
    if (sourceIndex < 0) return;

    const targetIndex = Math.min(
      this.model.length - 1,
      Math.max(0, Math.trunc(displayedPosition) - 1)
    );
    const reordered = [...this.model];
    const [movedParameter] = reordered.splice(sourceIndex, 1);
    reordered.splice(targetIndex, 0, movedParameter);
    this.modelChange.emit(reordered.map((item, position) => ({ ...item, position })));
  }

  protected updateAllowedValues(parameter: DatasetWebServiceScalarParameterForm, values: DatasetEnumOptionForm[]): void {
    if ('allowedValues' in parameter) {
      parameter.allowedValues = values;
      this.emitModelChange();
    }
  }

  private createParameter(kind: ScalarParameterKind): DatasetWebServiceScalarParameterForm {
    const common = {
      position: this.model.length,
      name: '',
      label: '',
      description: '',
      required: false,
      readOnly: false,
      role: '' as const
    };

    switch (kind) {
      case 'STRING':
        return { kind, ...common, defaultValue: [], allowedValues: [], pattern: '' };
      case 'BOOLEAN':
        return { kind, ...common, defaultValue: null };
      case 'INTEGER':
      case 'FLOAT':
        return { kind, ...common, minimum: '', maximum: '', defaultValue: [], allowedValues: [] };
      case 'DATETIME':
        return { kind, ...common, minimum: '', maximum: '', defaultValue: '', layout: '' };
    }
  }

}
