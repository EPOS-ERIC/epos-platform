import { Component, EventEmitter, Input, Output } from '@angular/core';
import { NgTemplateOutlet } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { ContactPointsComponent } from '../contact-points/contact-points.component';
import { ProvidersComponent } from '../providers/providers.component';
import { WebServiceParametersComponent } from './web-service-parameters.component';
import { ScalarParametersEditorComponent } from './scalar-parameters-editor.component';
import { DistributionConversionsComponent } from '../distribution/distribution-conversions.component';
import { FieldInfoComponent } from '../../../../shared/ui/field-info.component';
import { ReadonlyFieldComponent } from '../../../../shared/ui/readonly-field.component';
import { BulkValuesDialogComponent } from '../../../../shared/ui/bulk-values-dialog.component';
import { SplitAddButtonComponent } from '../../../../shared/ui/split-add-button.component';
import { LayerStylesEditorComponent } from './layer-styles-editor.component';
import { httpUrlValidationMessage } from '../../../../shared/http-url';
import type {
  DatasetWebServiceConfigurationForm,
  DatasetWebServiceForm,
  DatasetWebServiceParameterForm,
  DatasetWebServiceScalarParameterForm,
  DatasetProviderForm
} from '../../../../models/dataset-detail-form';

type ParameterCollection =
  | 'parameters'
  | 'getMapParameters'
  | 'getFeatureInfoParameters'
  | 'getTileParameters';

type LayerConfiguration = Extract<DatasetWebServiceConfigurationForm, { type: 'WMS' | 'WMTS' }>;
type LayerForm = LayerConfiguration['layers'][number];

@Component({
  selector: 'app-web-service',
  imports: [BulkValuesDialogComponent,
            FieldInfoComponent,
            FormsModule,
            NgTemplateOutlet,
            ContactPointsComponent,
            DistributionConversionsComponent,
            ProvidersComponent,
            ReadonlyFieldComponent,
            LayerStylesEditorComponent,
            ScalarParametersEditorComponent,
            SplitAddButtonComponent,
            WebServiceParametersComponent
  ],
  templateUrl: './web-service.component.html',
  styleUrl: './web-service.component.css'
})
export class WebServiceComponent {
  protected readonly httpUrlValidationMessage = httpUrlValidationMessage;
  @Input() model: DatasetWebServiceForm | null = null;
  @Input() distributionId = '';
  @Input() groupId = '';
  @Input() nativeFormats: string[] = [];
  @Input() comparisonModel: DatasetWebServiceForm | null = null;
  @Input() disabled = false;
  @Input() readonlyView = false;
  @Input() comparisonMode = false;
  @Input() comparisonSide: 'left' | 'right' = 'left';
  @Input() comparisonSelectedParameterResourceId: string | null = null;
  @Output() modelChange = new EventEmitter<DatasetWebServiceForm>();
  @Output() comparisonSelectedParameterResourceIdChange = new EventEmitter<string>();

  protected readonly methods = ['GET', 'POST', 'PUT', 'DELETE'] as const;
  protected readonly types: readonly DatasetWebServiceConfigurationForm['type'][] = ['HTTP', 'WFS', 'WMS', 'WMTS'];
  protected readonly visibleOnOptions: readonly DatasetWebServiceForm['visibleOn'][number][] = ['GRAPH', 'TABLE', 'MAP'];
  protected layerBulkDialogOpen = false;
  protected layerBulkError = '';

  protected emitModelChange(): void {
    this.modelChange.emit(this.model as DatasetWebServiceForm);
  }

  protected onProviderChange(provider: DatasetProviderForm): void {
    if (!this.model) {
      return;
    }

    this.model.provider = provider;
    this.emitModelChange();
  }

  protected onContactPointsChange(contactPoints: string[]): void {
    if (!this.model) {
      return;
    }

    this.model.contactPoints = contactPoints;
    this.emitModelChange();
  }

  protected onConfigurationTypeChange(type: DatasetWebServiceConfigurationForm['type']): void {
    if (!this.model || this.model.configuration.type === type) return;
    this.model.configuration = this.emptyConfiguration(type);
    this.emitModelChange();
  }

  protected toggleDynamic(checked: boolean): void {
    if (!this.model) return;

    const type = checked ? 'DYNAMIC' : 'HTTP';
    if (this.model.configuration.type === type) return;
    this.model.configuration = this.emptyConfiguration(type);
    this.emitModelChange();
  }

  protected onBodyParametersChange(parameters: DatasetWebServiceScalarParameterForm[]): void {
    if (
      this.model?.configuration.type === 'HTTP' ||
      this.model?.configuration.type === 'DYNAMIC'
    ) {
      this.model.configuration.bodyParameters = parameters;
      this.emitModelChange();
    }
  }

  protected joinValues(values: string[]): string {
    return values.join(', ');
  }

  protected splitValues(value: string): string[] {
    return value.split(',').map((item) => item.trim()).filter(Boolean);
  }

  protected comparisonParameters(collection: ParameterCollection): DatasetWebServiceParameterForm[] {
    const configuration = this.comparisonModel?.configuration;
    if (!configuration) {
      return [];
    }

    switch (collection) {
      case 'parameters':
        return configuration.type === 'HTTP' || configuration.type === 'DYNAMIC' || configuration.type === 'WFS'
          ? configuration.parameters
          : [];
      case 'getMapParameters':
        return configuration.type === 'WMS' ? configuration.getMapParameters : [];
      case 'getFeatureInfoParameters':
        return configuration.type === 'WMS' || configuration.type === 'WMTS'
          ? configuration.getFeatureInfoParameters
          : [];
      case 'getTileParameters':
        return configuration.type === 'WMTS' ? configuration.getTileParameters : [];
    }
  }

  protected addLayer(): void {
    if (this.disabled || this.readonlyView || this.comparisonMode) return;
    const configuration = this.model?.configuration;
    if (configuration?.type === 'WMS' || configuration?.type === 'WMTS') {
      configuration.layers.push({ name: '', defaultStyle: '', styles: [] });
      this.emitModelChange();
    }
  }

  protected openLayerBulkDialog(): void {
    if (this.disabled || this.readonlyView || this.comparisonMode) return;
    this.layerBulkError = '';
    this.layerBulkDialogOpen = true;
  }

  protected closeLayerBulkDialog(): void {
    this.layerBulkDialogOpen = false;
    this.layerBulkError = '';
  }

  protected addMultipleLayers(values: string): void {
    if (this.disabled || this.readonlyView || this.comparisonMode) return;
    const configuration = this.model?.configuration;
    if (configuration?.type !== 'WMS' && configuration?.type !== 'WMTS') return;

    const names = values.split(/[\r\n,]+/).map((value) => value.trim()).filter(Boolean);
    if (!names.length) {
      this.layerBulkError = 'Enter at least one layer name.';
      return;
    }

    const knownNames = new Set(configuration.layers.map((layer) => layer.name.trim()).filter(Boolean));
    const duplicate = names.find((name) => {
      if (knownNames.has(name)) return true;
      knownNames.add(name);
      return false;
    });
    if (duplicate) {
      this.layerBulkError = `The layer "${duplicate}" already exists.`;
      return;
    }

    configuration.layers.push(...names.map((name) => ({ name, defaultStyle: '', styles: [] })));
    this.emitModelChange();
    this.closeLayerBulkDialog();
  }

  protected removeLayer(index: number): void {
    if (this.disabled || this.readonlyView || this.comparisonMode) return;
    const configuration = this.model?.configuration;
    if (configuration?.type === 'WMS' || configuration?.type === 'WMTS') {
      const [removedLayer] = configuration.layers.splice(index, 1);
      if (removedLayer && configuration.defaultLayer === removedLayer.name) {
        configuration.defaultLayer = '';
      }
      this.emitModelChange();
    }
  }

  protected setDefaultLayer(
    configuration: LayerConfiguration,
    layerName: string,
    checked: boolean
  ): void {
    const normalizedName = layerName.trim();
    if (checked && normalizedName) {
      configuration.defaultLayer = layerName;
    } else if (!checked && configuration.defaultLayer === layerName) {
      configuration.defaultLayer = '';
    }
    this.emitModelChange();
  }

  protected updateLayerName(
    configuration: LayerConfiguration,
    layer: LayerForm,
    name: string
  ): void {
    const wasDefault = configuration.defaultLayer === layer.name;
    layer.name = name;
    if (wasDefault) {
      configuration.defaultLayer = name;
    }
    this.emitModelChange();
  }

  protected toggleVisibleOn(value: DatasetWebServiceForm['visibleOn'][number], checked: boolean): void {
    if (!this.model) {
      return;
    }

    this.model.visibleOn = checked
      ? Array.from(new Set([...this.model.visibleOn, value]))
      : this.model.visibleOn.filter((currentValue) => currentValue !== value);
    this.emitModelChange();
  }

  private emptyConfiguration(
    type: DatasetWebServiceConfigurationForm['type'],
  ): DatasetWebServiceConfigurationForm {
    switch (type) {
      case 'HTTP':
      case 'DYNAMIC':
        return { type, templateUrl: '', method: 'GET', format: '', bodyContentType: '', bodyTemplate: '', bodyRequired: true, bodyParameters: [], parameters: [] };
      case 'WFS':
        return { type, getFeatureTemplateUrl: '', version: '2.0.0', featureTypes: [], defaultFeatureType: '', format: '', parameters: [] };
      case 'WMS':
        return { type, capabilitiesUrl: '', defaultLayer: '', layers: [{ name: '', defaultStyle: '', styles: [''] }], transparencyEditable: false, defaultTransparency: true, getMapParameters: [], getFeatureInfoParameters: [] };
      case 'WMTS':
        return { type, capabilitiesUrl: '', defaultLayer: '', layers: [{ name: '', defaultStyle: '', styles: [] }], getTileParameters: [], getFeatureInfoParameters: [] };
    }
  }
}
