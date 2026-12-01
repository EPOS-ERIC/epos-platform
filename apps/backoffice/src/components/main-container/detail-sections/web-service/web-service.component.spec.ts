import { TestBed } from '@angular/core/testing';
import { of } from 'rxjs';

import type { DatasetWebServiceForm } from '../../../../models/dataset-detail-form';
import { ApiService } from '../../../../services/api.service';
import { WebServiceComponent } from './web-service.component';

describe('WebServiceComponent', () => {
  beforeEach(() => {
    TestBed.configureTestingModule({
      imports: [WebServiceComponent],
      providers: [{
        provide: ApiService,
        useValue: {
          getContactPoints: () => of([]),
          getOrganizations: () => of([])
        }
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
      '.web-service-choice-row input[type="checkbox"]'
    ) as HTMLInputElement;

    dynamicCheckbox.checked = true;
    dynamicCheckbox.dispatchEvent(new Event('change'));
    fixture.detectChanges();

    expect(model.configuration.type).toBe('DYNAMIC');
    expect(fixture.nativeElement.querySelector('.web-service-type-select')).toBeNull();

    const checkedDynamicCheckbox = fixture.nativeElement.querySelector(
      '.web-service-choice-row input[type="checkbox"]'
    ) as HTMLInputElement;
    checkedDynamicCheckbox.checked = false;
    checkedDynamicCheckbox.dispatchEvent(new Event('change'));
    fixture.detectChanges();

    expect(model.configuration.type).toBe('HTTP');
    expect(fixture.nativeElement.querySelector('.web-service-type-select')).not.toBeNull();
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
});

function webServiceModel(): DatasetWebServiceForm {
  return {
    visibleOn: [],
    provider: { id: '', name: '' },
    documentationUri: '',
    contactPoints: [],
    keywords: [],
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
