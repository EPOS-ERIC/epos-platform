import { TestBed } from '@angular/core/testing';
import { of } from 'rxjs';
import { vi } from 'vitest';

import type { SoftwareApplicationResourceMetadata } from '../../../../../generated/backofficeSchemas';
import { ApiService } from '../../../../services/api.service';
import { SoftwareGeneralInformationComponent } from './software-general-information.component';

describe('SoftwareGeneralInformationComponent', () => {
  const apiService = {
    getOrganizations: vi.fn(() => of([
      { id: 'creator-id', name: 'Creator Organization' }
    ]))
  };

  beforeEach(() => {
    vi.clearAllMocks();
    TestBed.configureTestingModule({
      imports: [SoftwareGeneralInformationComponent],
      providers: [{ provide: ApiService, useValue: apiService }]
    });
  });

  it('renders creator names without exposing their identifiers', () => {
    const fixture = TestBed.createComponent(SoftwareGeneralInformationComponent);
    fixture.componentRef.setInput('model', applicationMetadata());
    fixture.componentRef.setInput('disabled', true);
    fixture.detectChanges();

    expect(fixture.nativeElement.textContent).toContain('Creator Organization');
    expect(fixture.nativeElement.textContent).not.toContain('creator-id');
    expect(apiService.getOrganizations).not.toHaveBeenCalled();
  });

  it('selects creators as resource references from the organizations catalog', () => {
    const fixture = TestBed.createComponent(SoftwareGeneralInformationComponent);
    const metadata = applicationMetadata([]);
    fixture.componentRef.setInput('model', metadata);
    fixture.detectChanges();

    const element = fixture.nativeElement as HTMLElement;
    const addButton = Array.from(element.querySelectorAll<HTMLButtonElement>('button'))
      .find((button) => button.textContent?.trim() === 'Add Creator');
    addButton?.click();

    expect(metadata.creators).toEqual([{ id: 'creator-id', name: 'Creator Organization' }]);
  });

  it('highlights an invalid URL and shows the validation detail inline', () => {
    const fixture = TestBed.createComponent(SoftwareGeneralInformationComponent);
    fixture.componentRef.setInput('model', {
      ...applicationMetadata(),
      main_entity_of_page: 'example.org'
    });
    fixture.detectChanges();

    const webpageField = Array.from<HTMLElement>(fixture.nativeElement.querySelectorAll('.detail-field'))
      .find((field) => field.querySelector('.detail-label')?.textContent?.trim() === 'Webpage');
    expect(webpageField?.querySelector('input')?.classList.contains('app-input--invalid')).toBe(true);
    expect(webpageField?.querySelector('.app-field-error')?.textContent).toContain(
      'Webpage must be an absolute HTTP(S) URL with a host.'
    );
  });

  it('marks blank required fields as invalid', () => {
    const fixture = TestBed.createComponent(SoftwareGeneralInformationComponent);
    fixture.componentRef.setInput('model', {
      ...applicationMetadata(),
      name: ' ',
      description: ''
    });
    fixture.detectChanges();

    const invalidFields = fixture.nativeElement.querySelectorAll('.app-input--invalid') as NodeListOf<HTMLElement>;
    expect(invalidFields).toHaveLength(2);
    expect(fixture.nativeElement.textContent).toContain('Title is required.');
    expect(fixture.nativeElement.textContent).toContain('Description is required.');
  });
});

function applicationMetadata(creators = [{ id: 'creator-id', name: 'Creator Organization' }]): SoftwareApplicationResourceMetadata {
  return {
    resource_type: 'software-application',
    name: 'Application',
    description: 'Description',
    keywords: [],
    creators,
    identifiers: [],
    contact_points: [],
    categories: []
  };
}
