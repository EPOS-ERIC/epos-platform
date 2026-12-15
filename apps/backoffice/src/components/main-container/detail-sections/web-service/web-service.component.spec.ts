import { TestBed } from '@angular/core/testing';
import { of } from 'rxjs';

import type { DatasetWebServiceConfigurationForm, DatasetWebServiceForm } from '../../../../models/dataset-detail-form';
import { ApiService } from '../../../../services/api.service';
import { ToastService } from '../../../../services/toast.service';
import { CurrentUserStore } from '../../../../stores/current-user.store';
import { WebServiceComponent } from './web-service.component';

describe('WebServiceComponent', () => {
  beforeEach(() => {
    TestBed.configureTestingModule({
      imports: [WebServiceComponent],
      providers: [{
        provide: ApiService,
        useValue: {
          getContactPoints: () => of([]),
          getOrganizations: () => of([]),
          listDistributionConversionRelations: () => of([])
        }
      }, {
        provide: CurrentUserStore,
        useValue: { hasGlobalPermission: () => false }
      }, {
        provide: ToastService,
        useValue: { error: () => undefined, success: () => undefined }
      }]
    });
  });

  it('uses the type field for Dynamic and restores the default dropdown type when unchecked', () => {
    const fixture = TestBed.createComponent(WebServiceComponent);
    const model = webServiceModel();
    fixture.componentRef.setInput('model', model);
    fixture.detectChanges();

    expect(fixture.nativeElement.querySelector('.web-service-type-select')).not.toBeNull();
    const dynamicCheckbox = fixture.nativeElement.querySelector(
      '.dynamic-web-service-field input[type="checkbox"]'
    ) as HTMLInputElement;

    dynamicCheckbox.checked = true;
    dynamicCheckbox.dispatchEvent(new Event('change'));
    fixture.detectChanges();

    expect(model.configuration.type).toBe('DYNAMIC');
    expect(fixture.nativeElement.querySelector('.web-service-type-select')).toBeNull();
    expect(fixture.nativeElement.querySelector('.dynamic-configuration-hint')?.textContent)
      .toContain('have a default value');
    expect(fixture.nativeElement.querySelector('.dynamic-configuration-hint')?.textContent)
      .not.toContain('have no default');

    const checkedDynamicCheckbox = fixture.nativeElement.querySelector(
      '.dynamic-web-service-field input[type="checkbox"]'
    ) as HTMLInputElement;
    checkedDynamicCheckbox.checked = false;
    checkedDynamicCheckbox.dispatchEvent(new Event('change'));
    fixture.detectChanges();

    expect(model.configuration.type).toBe('HTTP');
    expect(fixture.nativeElement.querySelector('.web-service-type-select')).not.toBeNull();
  });

  it('shows the Dynamic checkbox only for HTTP configurations', () => {
    const configurations: DatasetWebServiceConfigurationForm[] = [
      {
        type: 'WFS',
        getFeatureTemplateUrl: 'https://example.org/wfs',
        version: '2.0.0',
        featureTypes: ['roads'],
        defaultFeatureType: 'roads',
        format: 'application/geo+json',
        parameters: []
      },
      {
        type: 'WMS',
        capabilitiesUrl: 'https://example.org/wms',
        defaultLayer: 'roads',
        layers: [{ name: 'roads', defaultStyle: '', styles: [] }],
        transparencyEditable: false,
        defaultTransparency: true,
        getMapParameters: [],
        getFeatureInfoParameters: []
      },
      {
        type: 'WMTS',
        capabilitiesUrl: 'https://example.org/wmts',
        defaultLayer: 'roads',
        layers: [{ name: 'roads', defaultStyle: '', styles: [] }],
        getTileParameters: [],
        getFeatureInfoParameters: []
      }
    ];

    for (const configuration of configurations) {
      const fixture = TestBed.createComponent(WebServiceComponent);
      fixture.componentRef.setInput('model', { ...webServiceModel(), configuration });
      fixture.detectChanges();

      expect(fixture.nativeElement.querySelector('.dynamic-web-service-field')).toBeNull();
    }
  });

  it('shows HTTP parameters expanded before the request body', () => {
    const fixture = TestBed.createComponent(WebServiceComponent);
    fixture.componentRef.setInput('model', webServiceModel());
    fixture.componentRef.setInput('distributionId', 'distribution-id');
    fixture.detectChanges();

    const parameters = fixture.nativeElement.querySelector(
      'app-web-service-parameters > details'
    ) as HTMLDetailsElement;
    const requestBody = fixture.nativeElement.querySelector('#webservice-body') as HTMLDetailsElement;
    const conversions = fixture.nativeElement.querySelector('#webservice-conversions') as HTMLDetailsElement;
    const requestCard = fixture.nativeElement.querySelector('.webservice-request-card') as HTMLElement;
    const documentation = fixture.nativeElement.querySelector('#webservice-documentation') as HTMLElement;
    const templateUrlField = Array.from(
      fixture.nativeElement.querySelectorAll('label.detail-field') as NodeListOf<HTMLLabelElement>
    ).find((label) => label.textContent?.includes('Template URL'));

    expect(parameters.open).toBe(true);
    expect(requestBody.open).toBe(false);
    expect(conversions.open).toBe(false);
    expect(requestCard.contains(parameters)).toBe(true);
    expect(requestCard.contains(requestBody)).toBe(true);
    expect(requestCard.contains(conversions)).toBe(true);
    expect(requestCard.contains(templateUrlField ?? null)).toBe(true);
    expect(requestCard.contains(documentation)).toBe(false);
    expect(requestBody.compareDocumentPosition(parameters) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    expect(parameters.compareDocumentPosition(conversions) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    expect(templateUrlField?.classList.contains('detail-field--full')).toBe(true);

    (parameters.querySelector('summary') as HTMLElement).click();
    fixture.detectChanges();
    expect(parameters.open).toBe(false);
  });

  it('groups protocol fields, parameters, and conversions for WFS, WMS, and WMTS', () => {
    const cases: { configuration: DatasetWebServiceConfigurationForm; parameterSections: number }[] = [{
      configuration: {
        type: 'WFS',
        getFeatureTemplateUrl: 'https://example.org/wfs',
        version: '2.0.0',
        featureTypes: ['roads'],
        defaultFeatureType: 'roads',
        format: 'application/geo+json',
        parameters: []
      },
      parameterSections: 1
    }, {
      configuration: {
        type: 'WMS',
        capabilitiesUrl: 'https://example.org/wms',
        defaultLayer: 'roads',
        layers: [{ name: 'roads', defaultStyle: '', styles: [] }],
        transparencyEditable: false,
        defaultTransparency: true,
        getMapParameters: [],
        getFeatureInfoParameters: []
      },
      parameterSections: 2
    }, {
      configuration: {
        type: 'WMTS',
        capabilitiesUrl: 'https://example.org/wmts',
        defaultLayer: 'roads',
        layers: [{ name: 'roads', defaultStyle: '', styles: [] }],
        getTileParameters: [],
        getFeatureInfoParameters: []
      },
      parameterSections: 2
    }];

    for (const testCase of cases) {
      const fixture = TestBed.createComponent(WebServiceComponent);
      fixture.componentRef.setInput('model', { ...webServiceModel(), configuration: testCase.configuration });
      fixture.componentRef.setInput('distributionId', 'distribution-id');
      fixture.detectChanges();

      const card = fixture.nativeElement.querySelector(
        `[aria-label="${testCase.configuration.type} configuration"]`
      ) as HTMLElement;
      const parameters = card.querySelectorAll('app-web-service-parameters');
      const conversions = fixture.nativeElement.querySelectorAll('app-distribution-conversions');

      expect(parameters).toHaveLength(testCase.parameterSections);
      expect(Array.from(parameters).every((section) => card.contains(section))).toBe(true);
      expect(Array.from(parameters).every((section) => !(section.querySelector('details') as HTMLDetailsElement).open)).toBe(true);
      expect(conversions).toHaveLength(1);
      expect(card.contains(conversions[0])).toBe(true);

      fixture.destroy();
    }
  });

  it('adds multiple WMS layers from comma or newline separated names', async () => {
    const fixture = TestBed.createComponent(WebServiceComponent);
    const model: DatasetWebServiceForm = {
      ...webServiceModel(),
      configuration: {
        type: 'WMS',
        capabilitiesUrl: 'https://example.org/wms',
        defaultLayer: 'Existing layer',
        layers: [{ name: 'Existing layer', defaultStyle: '', styles: [] }],
        transparencyEditable: false,
        defaultTransparency: true,
        getMapParameters: [],
        getFeatureInfoParameters: []
      }
    };
    const emissions: DatasetWebServiceForm[] = [];
    fixture.componentInstance.modelChange.subscribe((value) => emissions.push(value));
    fixture.componentRef.setInput('model', model);
    fixture.detectChanges();

    (fixture.nativeElement.querySelector('.split-add-toggle') as HTMLButtonElement).click();
    fixture.detectChanges();
    expect(fixture.nativeElement.querySelector('.split-add-menu')?.textContent).toContain('Add multiple layers');
    (fixture.nativeElement.querySelector('.split-add-menu button') as HTMLButtonElement).click();
    fixture.detectChanges();

    const textarea = fixture.nativeElement.querySelector('.bulk-values-textarea') as HTMLTextAreaElement;
    textarea.value = 'Temperature, Pressure\nWind speed';
    textarea.dispatchEvent(new Event('input'));
    await fixture.whenStable();
    fixture.detectChanges();
    (fixture.nativeElement.querySelector('.resource-dialog-actions .app-button--primary') as HTMLButtonElement).click();
    fixture.detectChanges();

    if (model.configuration.type !== 'WMS') throw new Error('Expected WMS configuration');
    expect(model.configuration.layers.map((layer) => layer.name)).toEqual([
      'Existing layer',
      'Temperature',
      'Pressure',
      'Wind speed'
    ]);
    expect(emissions).toHaveLength(1);
    expect(fixture.nativeElement.querySelector('app-bulk-values-dialog')).toBeNull();
  });

  it('selects the WMS default layer from the layer list and keeps it aligned when renamed', async () => {
    const fixture = TestBed.createComponent(WebServiceComponent);
    const model: DatasetWebServiceForm = {
      ...webServiceModel(),
      configuration: {
        type: 'WMS',
        capabilitiesUrl: 'https://example.org/wms',
        defaultLayer: 'roads',
        layers: [
          { name: 'roads', defaultStyle: '', styles: [] },
          { name: 'stations', defaultStyle: '', styles: [] }
        ],
        transparencyEditable: false,
        defaultTransparency: true,
        getMapParameters: [],
        getFeatureInfoParameters: []
      }
    };
    fixture.componentRef.setInput('model', model);
    fixture.detectChanges();

    const defaultLayerControls = fixture.nativeElement.querySelectorAll(
      '.layer-default-field > input'
    ) as NodeListOf<HTMLInputElement>;
    expect(Array.from(defaultLayerControls, (control) => control.checked)).toEqual([true, false]);
    expect(defaultLayerControls).toHaveLength(2);
    expect(Array.from(defaultLayerControls).every((control) => control.closest('.layer-card') !== null)).toBe(true);

    defaultLayerControls[1].checked = true;
    defaultLayerControls[1].dispatchEvent(new Event('change'));
    fixture.detectChanges();
    if (model.configuration.type !== 'WMS') throw new Error('Expected WMS configuration');
    expect(model.configuration.defaultLayer).toBe('stations');

    const secondLayer = fixture.nativeElement.querySelectorAll('.layer-card')[1] as HTMLElement;
    const secondLayerName = secondLayer.querySelector('label.detail-field input.app-input') as HTMLInputElement;
    secondLayerName.value = 'seismic-stations';
    secondLayerName.dispatchEvent(new Event('input'));
    await fixture.whenStable();
    expect(model.configuration.defaultLayer).toBe('seismic-stations');
  });
});

function webServiceModel(): DatasetWebServiceForm {
  return {
    visibleOn: [],
    provider: { id: '', name: '' },
    documentationUri: '',
    contactPoints: [],
    configuration: {
      type: 'HTTP',
      templateUrl: 'https://example.org/items',
      method: 'GET',
      format: 'application/json',
      bodyContentType: '',
      bodyTemplate: '',
      bodyRequired: true,
      bodyParameters: [],
      parameters: []
    }
  };
}
