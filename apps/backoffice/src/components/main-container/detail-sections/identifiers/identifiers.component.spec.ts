import { TestBed } from '@angular/core/testing';

import { IdentifiersComponent } from './identifiers.component';

describe('IdentifiersComponent', () => {
  it('marks the missing half of an incomplete identifier and explains that it will be discarded', () => {
    const fixture = TestBed.createComponent(IdentifiersComponent);
    fixture.componentRef.setInput('model', [{ type: 'DOI', value: '' }]);
    fixture.detectChanges();

    const inputs = fixture.nativeElement.querySelectorAll('input') as NodeListOf<HTMLInputElement>;
    expect(inputs[0].classList.contains('app-input--invalid')).toBe(false);
    expect(inputs[1].classList.contains('app-input--invalid')).toBe(true);
    expect(inputs[1].getAttribute('aria-invalid')).toBe('true');
    expect(fixture.nativeElement.querySelector('.identifier-incomplete-message')?.textContent).toContain(
      'This identifier will not be saved.'
    );
  });

  it('does not flag an empty or complete identifier pair', () => {
    const fixture = TestBed.createComponent(IdentifiersComponent);
    fixture.componentRef.setInput('model', [
      { type: '', value: '' },
      { type: 'DOI', value: '10.1234/example' }
    ]);
    fixture.detectChanges();

    expect(fixture.nativeElement.querySelector('.app-input--invalid')).toBeNull();
    expect(fixture.nativeElement.querySelector('.identifier-incomplete-message')).toBeNull();
  });
});
