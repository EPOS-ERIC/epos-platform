import { TestBed } from '@angular/core/testing';

import { IdentifiersComponent } from './identifiers.component';

describe('IdentifiersComponent', () => {
  it('marks the missing half of an incomplete identifier and explains that it blocks saving', () => {
    const fixture = TestBed.createComponent(IdentifiersComponent);
    fixture.componentRef.setInput('model', [{ type: 'DOI', value: '' }]);
    fixture.detectChanges();

    const inputs = fixture.nativeElement.querySelectorAll('input') as NodeListOf<HTMLInputElement>;
    expect(inputs[0].classList.contains('app-input--invalid')).toBe(false);
    expect(inputs[1].classList.contains('app-input--invalid')).toBe(true);
    expect(inputs[1].getAttribute('aria-invalid')).toBe('true');
    expect(fixture.nativeElement.querySelector('.identifier-incomplete-message')?.textContent).toContain(
      'Complete both fields before saving.'
    );
  });

  it('flags both fields of an empty identifier row', () => {
    const fixture = TestBed.createComponent(IdentifiersComponent);
    fixture.componentRef.setInput('model', [{ type: '', value: '' }]);
    fixture.detectChanges();

    expect(fixture.nativeElement.querySelectorAll('.app-input--invalid')).toHaveLength(2);
    expect(fixture.nativeElement.querySelector('.identifier-incomplete-message')?.textContent).toContain(
      'Complete both fields before saving.'
    );
  });

  it('does not flag a complete identifier pair', () => {
    const fixture = TestBed.createComponent(IdentifiersComponent);
    fixture.componentRef.setInput('model', [{ type: 'DOI', value: '10.1234/example' }]);
    fixture.detectChanges();

    expect(fixture.nativeElement.querySelector('.app-input--invalid')).toBeNull();
    expect(fixture.nativeElement.querySelector('.identifier-incomplete-message')).toBeNull();
  });

  it('removes the final identifier instead of replacing it with an empty row', () => {
    const fixture = TestBed.createComponent(IdentifiersComponent);
    const model = [{ type: 'DOI', value: '10.1234/example' }];
    const emissions: typeof model[] = [];
    fixture.componentRef.setInput('model', model);
    fixture.componentInstance.modelChange.subscribe((value) => emissions.push(value));
    fixture.detectChanges();

    (fixture.nativeElement.querySelector('.identifier-remove') as HTMLButtonElement).click();

    expect(model).toEqual([]);
    expect(emissions).toEqual([[]]);
  });
});
