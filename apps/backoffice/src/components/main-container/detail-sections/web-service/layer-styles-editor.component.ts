import { Component, EventEmitter, Input, Output } from '@angular/core';
import { FormsModule } from '@angular/forms';

import type { DatasetWebServiceConfigurationForm } from '../../../../models/dataset-detail-form';
import { FieldInfoComponent } from '../../../../shared/ui/field-info.component';

type LayerConfiguration = Extract<DatasetWebServiceConfigurationForm, { type: 'WMS' | 'WMTS' }>;
type LayerForm = LayerConfiguration['layers'][number];

@Component({
  selector: 'app-layer-styles-editor',
  imports: [FieldInfoComponent, FormsModule],
  templateUrl: './layer-styles-editor.component.html',
  styleUrl: './layer-styles-editor.component.css'
})
export class LayerStylesEditorComponent {
  @Input({ required: true }) model!: LayerForm;
  @Input() disabled = false;
  @Input() readonlyView = false;
  @Output() modelChange = new EventEmitter<LayerForm>();

  protected addStyle(): void {
    if (this.disabled || this.readonlyView) return;
    this.model.styles.push('');
    this.emitModelChange();
  }

  protected removeStyle(index: number): void {
    if (this.disabled || this.readonlyView) return;
    const [removedStyle] = this.model.styles.splice(index, 1);
    if (removedStyle !== undefined && this.model.defaultStyle === removedStyle) {
      this.model.defaultStyle = '';
    }
    this.emitModelChange();
  }

  protected updateStyle(index: number, style: string): void {
    const currentStyle = this.model.styles[index] ?? '';
    const wasDefault = !!currentStyle.trim() && this.model.defaultStyle === currentStyle;
    this.model.styles[index] = style;
    if (wasDefault) {
      this.model.defaultStyle = style;
    }
    this.emitModelChange();
  }

  protected setDefaultStyle(style: string, checked: boolean): void {
    const normalizedStyle = style.trim();
    if (checked && normalizedStyle) {
      this.model.defaultStyle = style;
    } else if (!checked && this.model.defaultStyle === style) {
      this.model.defaultStyle = '';
    }
    this.emitModelChange();
  }

  private emitModelChange(): void {
    this.modelChange.emit(this.model);
  }
}
