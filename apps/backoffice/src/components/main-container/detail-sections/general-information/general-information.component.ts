import { Component, EventEmitter, Input, Output } from '@angular/core';
import { FormsModule } from '@angular/forms';

import type { DatasetDetailForm } from '../../../../models/dataset-detail-form';
import { enumLabel } from '../../../../shared/enum-label';
import { httpUrlValidationMessage, urlComparisonKey } from '../../../../shared/http-url';
import { utcDateTimeDisplayValue } from '../../../../shared/utc-date-time';
import { FieldInfoComponent } from '../../../../shared/ui/field-info.component';
import { AppIconComponent } from '../../../../shared/ui/app-icon.component';
import { KeywordChipsComponent } from '../../../../shared/ui/keyword-chips.component';
import { ReadonlyFieldComponent } from '../../../../shared/ui/readonly-field.component';

@Component({
  selector: 'app-general-information',
  imports: [AppIconComponent, FieldInfoComponent, FormsModule, KeywordChipsComponent, ReadonlyFieldComponent],
  templateUrl: './general-information.component.html',
  styleUrl: './general-information.component.css'
})
export class GeneralInformationComponent {
  protected readonly enumLabel = enumLabel;
  protected readonly httpUrlValidationMessage = httpUrlValidationMessage;
  protected readonly utcDateTimeDisplayValue = utcDateTimeDisplayValue;
  protected readonly accrualPeriodicities: readonly Exclude<DatasetDetailForm['accrualPeriodicity'], ''>[] = [
    'TRIENNIAL', 'BIENNIAL', 'ANNUAL', 'SEMIANNUAL', 'THREE_TIMES_A_YEAR', 'QUARTERLY',
    'BIMONTHLY', 'MONTHLY', 'SEMIMONTHLY', 'BIWEEKLY', 'THREE_TIMES_A_MONTH', 'WEEKLY',
    'SEMIWEEKLY', 'THREE_TIMES_A_WEEK', 'DAILY', 'CONTINUOUS', 'IRREGULAR'
  ];
  protected readonly datasetTypes: readonly Exclude<DatasetDetailForm['type'], ''>[] = [
    'RELEASE', 'SCHEMA', 'APROF', 'CODE_LIST', 'CORE_COMP', 'DIRECTORY', 'DOMAIN_MODEL',
    'DSCRP_SERV', 'GEOSPATIAL', 'GLOSSARY', 'HVD', 'IEPD', 'OP_DATPRO', 'STATISTICAL',
    'STYLES', 'SYNTAX_ECD_SCHEME', 'SYNTHETIC_DATA', 'TAXONOMY', 'TEST_DATA', 'ENVIRONMENTAL'
  ];
  protected readonly datasetAccessRight: readonly Exclude<DatasetDetailForm['accessRight'], ''>[] = [
    "NON_PUBLIC",
    "NORMAL",
    "OP_DATPRO",
    "PUBLIC",
    "RESTRICTED",
    "CONFIDENTIAL",
    "SENSITIVE"
  ];
  @Input() model: DatasetDetailForm | null = null;
  @Input() disabled = false;
  @Input() warningKind: 'none' | 'error' = 'none';
  @Input() warningMessage = '';
  @Input() readonlyView = false;
  @Output() modelChange = new EventEmitter<DatasetDetailForm>();

  protected emitModelChange(): void {
    if (this.model) {
      this.modelChange.emit(this.model);
    }
  }

  protected requiredFieldMessage(value: string, label: string): string | null {
    return value.trim() ? null : `${label} is required.`;
  }

  protected dataSourceValidationMessage(dataSources: string[]): string | null {
    const seen = new Set<string>();
    for (const [index, dataSource] of dataSources.entries()) {
      const message = httpUrlValidationMessage(dataSource, `Data source ${index + 1}`, true);
      if (message) return message;

      const normalized = urlComparisonKey(dataSource);
      if (seen.has(normalized)) return `Data source ${index + 1} duplicates another data source.`;
      seen.add(normalized);
    }
    return null;
  }

  protected updateKeywords(keywords: string[]): void {
    if (!this.model) return;
    this.model.keywords = keywords;
    this.emitModelChange();
  }

  protected addDataSource(): void {
    if (!this.model) return;
    this.model.dataSources.push('');
    this.emitModelChange();
  }

  protected updateDataSource(index: number, dataSource: string): void {
    if (!this.model) return;
    this.model.dataSources[index] = dataSource;
    this.emitModelChange();
  }

  protected removeDataSource(index: number): void {
    if (!this.model) return;
    this.model.dataSources.splice(index, 1);
    this.emitModelChange();
  }
}
