import { TestBed } from '@angular/core/testing';

import type { DatasetDetailForm } from '../../../../models/dataset-detail-form';
import { GeneralInformationComponent } from './general-information.component';

describe('GeneralInformationComponent', () => {
  beforeEach(() => {
    TestBed.configureTestingModule({
      imports: [GeneralInformationComponent]
    });
  });

  it('renders data sources as a read-only list instead of chips', () => {
    const fixture = TestBed.createComponent(GeneralInformationComponent);
    fixture.componentRef.setInput('model', datasetForm([
      'https://example.test/source-one',
      'https://example.test/source-two'
    ]));
    fixture.componentRef.setInput('readonlyView', true);
    fixture.detectChanges();

    const items = fixture.nativeElement.querySelectorAll('.data-source-list--readonly li') as NodeListOf<HTMLElement>;
    expect(Array.from(items, (item) => item.textContent?.trim())).toEqual([
      'https://example.test/source-one',
      'https://example.test/source-two'
    ]);
    expect(fixture.nativeElement.querySelector('.data-source-list--readonly app-keyword-chips')).toBeNull();
  });

  it('adds and removes editable data source rows', () => {
    const fixture = TestBed.createComponent(GeneralInformationComponent);
    const model = datasetForm(['https://example.test/source']);
    fixture.componentRef.setInput('model', model);
    fixture.detectChanges();

    (fixture.nativeElement.querySelector('.data-source-actions button') as HTMLButtonElement).click();
    fixture.detectChanges();
    expect(model.dataSources).toEqual(['https://example.test/source', '']);
    expect(fixture.nativeElement.querySelectorAll('.data-source-row')).toHaveLength(2);

    (fixture.nativeElement.querySelector('.data-source-remove') as HTMLButtonElement).click();
    fixture.detectChanges();
    expect(model.dataSources).toEqual(['']);
    expect(fixture.nativeElement.querySelectorAll('.data-source-row')).toHaveLength(1);
  });

  it('shows a validation error for data sources with equivalent scheme and host casing', () => {
    const fixture = TestBed.createComponent(GeneralInformationComponent);
    fixture.componentRef.setInput('model', datasetForm([
      'https://example.test/source',
      '  HTTPS://EXAMPLE.TEST/source  '
    ]));
    fixture.detectChanges();

    expect(fixture.nativeElement.querySelector('.app-field-error')?.textContent).toContain(
      'Data source 2 duplicates another data source.'
    );
  });
});

function datasetForm(dataSources: string[]): DatasetDetailForm {
  return {
    title: 'Dataset',
    description: 'Description',
    keywords: [],
    dataSources,
    accrualPeriodicity: '',
    accessRight: '',
    qualityAnnotation: '',
    conformsTo: '',
    provenance: '',
    type: '',
    version: '',
    spatialResolutionInMeters: '',
    temporalResolution: '',
    created: '',
    updated: '',
    spatial: {} as DatasetDetailForm['spatial'],
    temporalMode: 'calendar',
    temporal: {} as DatasetDetailForm['temporal'],
    geologicalTemporal: {} as DatasetDetailForm['geologicalTemporal'],
    persistentIdentifiers: [],
    contactPoints: [],
    providers: [],
    categories: [],
    distributions: []
  };
}
