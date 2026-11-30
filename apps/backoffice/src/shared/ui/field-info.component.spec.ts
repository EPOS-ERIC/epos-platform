import { TestBed } from '@angular/core/testing';

import { FieldInfoComponent } from './field-info.component';

describe('FieldInfoComponent', () => {
  it('exposes field help through an accessible tooltip', () => {
    const fixture = TestBed.createComponent(FieldInfoComponent);
    fixture.componentRef.setInput('field', 'spatialResolution');
    fixture.detectChanges();

    const trigger = fixture.nativeElement.querySelector('[role="button"]') as HTMLElement;
    const tooltip = fixture.nativeElement.querySelector('[role="tooltip"]') as HTMLElement;

    expect(trigger.getAttribute('tabindex')).toBe('0');
    expect(trigger.getAttribute('aria-describedby')).toBe(tooltip.id);
    expect(trigger.getAttribute('aria-label')).toContain('Information:');
    expect(tooltip.getAttribute('aria-label')).toContain('zero or greater');
  });

  it('toggles pinned help on click and closes on Escape', () => {
    const fixture = TestBed.createComponent(FieldInfoComponent);
    fixture.componentRef.setInput('field', 'title');
    fixture.detectChanges();

    const trigger = fixture.nativeElement.querySelector('[role="button"]') as HTMLElement;
    const tooltip = fixture.nativeElement.querySelector('[role="tooltip"]') as HTMLElement;
    trigger.click();
    fixture.detectChanges();
    expect(tooltip.classList).toContain('field-info-tooltip--pinned');

    trigger.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
    fixture.detectChanges();
    expect(tooltip.classList).not.toContain('field-info-tooltip--pinned');
  });
});
