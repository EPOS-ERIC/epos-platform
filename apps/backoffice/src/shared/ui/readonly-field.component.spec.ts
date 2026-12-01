import { TestBed } from '@angular/core/testing';

import { ReadonlyFieldComponent } from './readonly-field.component';

describe('ReadonlyFieldComponent', () => {
  it('renders values and a consistent empty state without form controls', () => {
    const fixture = TestBed.createComponent(ReadonlyFieldComponent);
    fixture.componentRef.setInput('label', 'Title');
    fixture.componentRef.setInput('value', 'Dataset title');
    fixture.componentRef.setInput('info', 'title');
    fixture.detectChanges();

    expect(fixture.nativeElement.textContent).toContain('Dataset title');
    expect(fixture.nativeElement.querySelector('input, textarea, select')).toBeNull();
    expect(fixture.nativeElement.querySelector('app-field-info')).not.toBeNull();

    fixture.componentRef.setInput('value', '');
    fixture.detectChanges();
    expect(fixture.nativeElement.textContent).toContain('Not specified');
  });
});
