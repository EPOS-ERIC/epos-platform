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
